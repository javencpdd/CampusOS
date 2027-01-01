package http_test

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/config"
)

const machinePath = "/api/machines/identity"

type machineClient struct {
	root, key string
	id        uuid.UUID
}

func startMachine(t *testing.T) (instance, machineClient) {
	t.Helper()
	k := rand.Text() + rand.Text()
	id := uuid.New()
	t.Setenv("CAMPUSOS_MACHINE_TOKEN_FIXTURE", k)
	s := startConfigured(t, func(c *config.Config) {
		pause(c)
		c.MachineCatalog = fmt.Sprintf(`[{"id":"%s","label":"资料服务","credential":"FIXTURE"}]`, id)
	})
	return s, machineClient{root: s.root, key: k, id: id}
}

func (m machineClient) request(t *testing.T, method, path string, body any, want int, adjust ...func(*http.Request)) []byte {
	t.Helper()
	var reader io.Reader
	if body != nil {
		wire, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(wire)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, m.root+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+m.key)
	if reader != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, change := range adjust {
		change(req)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != want || res.Header.Get("Set-Cookie") != "" || res.Header.Get("Cache-Control") != "no-store" ||
		res.Header.Get("X-Request-ID") == "" || bytes.Contains(data, []byte(m.key)) {
		t.Fatalf("machine response %s %d want %d", path, res.StatusCode, want)
	}
	return data
}

func TestMachineAudienceIsolation(t *testing.T) {
	s, m := startMachine(t)
	for _, b := range []browser{newBrowser(t, s.root), s.signedIn(t, s.data.Reader), s.owner(t)} {
		b.request(t, "GET", machinePath, nil, 401)
	}
	for _, alter := range []func(*http.Request){
		func(r *http.Request) { r.Header.Add("Authorization", "Bearer "+m.key) },
		func(r *http.Request) { r.Header.Set("Cookie", "campusos_user=unused") },
		func(r *http.Request) { r.Header.Del("Authorization") },
	} {
		m.request(t, "GET", machinePath, nil, 401, alter)
	}
	var got api.Machine
	if err := json.Unmarshal(m.request(t, "GET", machinePath, nil, 200), &got); err != nil || got.ID != m.id || got.Label != "资料服务" {
		t.Fatal("principal mismatch", err)
	}
	for _, p := range []string{"/api/documents", "/api/admin/scope", "/api/knowledge/documents"} {
		m.request(t, "GET", p, nil, 401)
	}
}
