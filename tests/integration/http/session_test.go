package http_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
	"github.com/campusos/CampusOS/tests/fixtures"
)

type browser struct {
	client *http.Client
	root   string
}

func newBrowser(t *testing.T, root string) browser {
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Timeout: 10 * time.Second}
	t.Cleanup(client.CloseIdleConnections)
	return browser{client, root}
}

func (b browser) request(t *testing.T, method, path string, body any, want int) ([]byte, *http.Response) {
	t.Helper()
	var buf io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		buf = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, b.root+path, buf)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := b.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	content, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	id := res.Header.Get("X-Request-ID")
	if _, err := uuid.Parse(id); err != nil || res.Header.Get("Cache-Control") != "no-store" || res.StatusCode != want {
		t.Fatalf("%s %s: status=%d (expected %d) request_id=%s", method, path, res.StatusCode, want, id)
	}
	if want >= 400 {
		var problem registry.Problem
		if err := json.Unmarshal(content, &problem); err != nil || problem.RequestID != id || problem.Code == "" {
			t.Fatal("incorrect error projection")
		}
	}
	return content, res
}

func credentials(p fixtures.Person) map[string]string {
	return map[string]string{"login": p.Login, "password": p.Password}
}

func TestRealSessionAndThreadHTTP(t *testing.T) {
	t.Parallel()
	cfg, pool := fixtures.Instance(t)
	site, err := fixtures.Seed(t.Context(), db.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	s, err := app.Start(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Stop(); err != nil {
			t.Error(err)
		}
	})
	root := "http://" + s.Addr().String()
	b := newBrowser(t, root)
	shared, private := "/api/threads/"+site.Shared.ID.String(), "/api/threads/"+site.Private.ID.String()
	b.request(t, "GET", shared, nil, 401)
	b.request(t, "GET", "/api/session", nil, 401)
	b.request(t, "POST", "/api/session", credentials(site.Admin), 401)
	bad := credentials(site.Author)
	bad["kind"] = "admin"
	b.request(t, "POST", "/api/session", bad, 400)
	b.request(t, "POST", "/api/session", map[string]string{"login": "u", "password": strings.Repeat("x", 1200)}, 413)
	for _, badRequest := range []struct {
		typ, origin string
		want        int
	}{
		{"text/plain", "", 415},
		{"application/json", "https://another.invalid", 403},
	} {
		req, err := http.NewRequest("POST", root+"/api/session", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", badRequest.origin)
		req.Header.Set("Content-Type", badRequest.typ)
		res, err := b.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != badRequest.want {
			t.Fatalf("origin/body: %d", res.StatusCode)
		}
	}
	content, res := b.request(t, "POST", "/api/session", credentials(site.Author), 200)
	cookies := res.Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].Path != "/api/" {
		t.Fatal("missing protected session cookie")
	}
	if bytes.Contains(content, []byte(cookies[0].Value)) || bytes.Contains(content, []byte(site.Author.Password)) {
		t.Fatal("credential in JSON")
	}
	b.request(t, "GET", "/api/session", nil, 200)
	b.request(t, "GET", private, nil, 200)
	// An older session must stop working after switching to another account.
	uri, _ := url.Parse(root + "/api/")
	previous := newBrowser(t, root)
	previous.client.Jar.SetCookies(uri, cookies)
	b.request(t, "POST", "/api/session", credentials(site.Reader), 200)
	previous.request(t, "GET", private, nil, 401)
	data, _ := b.request(t, "GET", shared, nil, 200)
	var post api.Thread
	if err = json.Unmarshal(data, &post); err != nil || post.Mine || post.ID != site.Shared.ID || post.Board != site.Board {
		t.Fatalf("unexpected post projection: %v", err)
	}
	for _, path := range []string{private, private + "?owner=" + site.Author.Account.ID.String(), "/api/threads/invalid", "/api/threads/" + uuid.NewString()} {
		data, _ := b.request(t, "GET", path, nil, 404)
		if !bytes.Contains(data, []byte("not_found")) || bytes.Contains(data, []byte("笔记")) {
			t.Fatal("private resource disclosed")
		}
	}
	if _, err := pool.Exec(t.Context(), "UPDATE community.threads SET status='withdrawn' WHERE id=$1", site.Shared.ID); err != nil {
		t.Fatal(err)
	}
	b.request(t, "GET", shared, nil, 404)
	b.request(t, "DELETE", "/api/session", nil, 204)
	b.request(t, "DELETE", "/api/session", nil, 204)
	b.request(t, "GET", shared, nil, 401)
}
