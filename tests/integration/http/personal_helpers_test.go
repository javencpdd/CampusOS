package http_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
	"github.com/campusos/CampusOS/tests/fixtures"
)

const (
	personalBase    = "/api/personal/v1"
	personalSession = personalBase + "/session"
	exchangePath    = personalBase + "/tokens"
	devicesPath     = "/api/account/devices"
	policyPath      = "/api/admin/personal-access"
)

type personalClient struct{ root, key string }

func (c personalClient) request(t *testing.T, method, path string, input any, want int, alter ...func(*http.Request)) []byte {
	t.Helper()
	var body io.Reader
	content := "application/json"
	switch v := input.(type) {
	case nil:
	case []byte:
		body = bytes.NewReader(v)
		content = "application/octet-stream"
	default:
		b, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, c.root+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", content)
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	for _, fn := range alter {
		fn(req)
	}
	client := http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	id := res.Header.Get("X-Request-ID")
	if _, parse := uuid.Parse(id); parse != nil || err != nil || res.StatusCode != want || res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("Set-Cookie") != "" || bytes.Contains(data, []byte(c.key)) {
		t.Fatalf("%s %s status %d, want %d, request %s", method, req.URL.Path, res.StatusCode, want, id)
	}
	if want >= 400 {
		var p registry.Problem
		if json.Unmarshal(data, &p) != nil || p.RequestID != id || p.Code == "" || want == 429 && res.Header.Get("Retry-After") == "" {
			t.Fatal("invalid error projection")
		}
	}
	return data
}

func personalResponse[T any](t *testing.T, c personalClient, method, path string, in any, want int) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(c.request(t, method, path, in, want), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func access(scopes ...string) api.Authorization {
	empty := api.ResourceSet{IDs: []uuid.UUID{}}
	return api.Authorization{Scopes: scopes, Resources: api.Resources{Boards: empty, Documents: empty, Files: empty}}
}

func configurePersonal(t *testing.T, owner browser, enabled bool, adjust ...func(*api.PersonalBudget)) api.PersonalUpdate {
	t.Helper()
	current := response[api.PersonalSettings](t, owner, "GET", policyPath, nil, 200)
	save := api.PersonalUpdate{PersonalBudget: current.PersonalBudget, ExpectedRevision: current.Revision, CommandID: uuid.New()}
	save.Enabled = enabled
	for _, f := range adjust {
		f(&save.PersonalBudget)
	}
	result := response[api.RoleVersion](t, owner, "PUT", policyPath, save, 200)
	if result.Revision != current.Revision+1 {
		t.Fatal("wrong policy revision")
	}
	return save
}

func issueRequest(p fixtures.Person, auth api.Authorization) api.IssueDevice {
	return api.IssueDevice{Authorization: auth, CommandID: uuid.New(), Password: p.Password, Label: "个人设备", Days: 30}
}

func personalDevice(t *testing.T, b browser, p fixtures.Person, auth api.Authorization) (api.DeviceSecret, personalClient) {
	t.Helper()
	secret := response[api.DeviceSecret](t, b, "POST", devicesPath, issueRequest(p, auth), 201)
	if len(secret.Key) < 70 || secret.Revision != 1 || secret.ID == uuid.Nil || time.Until(secret.ExpiresAt) < 29*24*time.Hour {
		t.Fatal("device not issued")
	}
	return secret, personalClient{b.root, secret.Key}
}

func (c personalClient) exchange(t *testing.T, auth api.Authorization) (api.Exchange, personalClient) {
	t.Helper()
	in := api.Exchange{Authorization: auth, CommandID: uuid.New(), GrantID: uuid.New()}
	token := personalResponse[api.AccessToken](t, c, "POST", exchangePath, in, 201)
	if len(token.AccessToken) < 70 || time.Until(token.ExpiresAt) > 5*time.Minute+time.Second || time.Until(token.ExpiresAt) < time.Minute {
		t.Fatal("incorrect token lifetime")
	}
	return in, personalClient{c.root, token.AccessToken}
}
