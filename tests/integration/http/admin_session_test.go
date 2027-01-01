package http_test

import (
	"encoding/json"
	"testing"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

func (s instance) owner(t *testing.T) browser {
	t.Helper()
	b := newBrowser(t, s.root)
	b.request(t, "POST", "/api/admin/session", credentials(s.data.Admin), 200)
	return b
}

func TestUserAndAdminSessionsAreIndependent(t *testing.T) {
	t.Parallel()
	s := start(t)
	b := newBrowser(t, s.root)
	b.request(t, "POST", "/api/admin/session", credentials(s.data.Author), 401)
	b.request(t, "POST", "/api/session", credentials(s.data.Admin), 401)
	_, res := b.request(t, "POST", "/api/admin/session", credentials(s.data.Admin), 200)
	cookies := res.Cookies()
	if len(cookies) != 1 || cookies[0].Name != "campusos_admin" || cookies[0].Path != "/api/admin/" || !cookies[0].HttpOnly {
		t.Fatal("incorrect administrative cookie")
	}
	b.request(t, "GET", "/api/session", nil, 401)
	b.request(t, "GET", "/api/threads", nil, 401)
	b.request(t, "GET", "/api/admin/session", nil, 200)
	check := func(path string, owner bool) {
		t.Helper()
		raw, _ := b.request(t, "GET", path, nil, 200)
		var scope api.Scope
		if json.Unmarshal(raw, &scope) != nil || scope.Owner != owner || scope.Boards == nil || len(scope.Boards) > 0 {
			t.Fatalf("scope %s", raw)
		}
	}
	check("/api/admin/scope", true)
	b.request(t, "POST", "/api/session", credentials(s.data.Author), 200)
	check("/api/admin/scope", true)
	check("/api/scope", false)
	b.request(t, "GET", "/api/threads/"+s.data.Private.ID.String(), nil, 200)
	b.request(t, "DELETE", "/api/session", nil, 204)
	b.request(t, "GET", "/api/session", nil, 401)
	check("/api/admin/scope", true)
	b.request(t, "POST", "/api/session", credentials(s.data.Author), 200)
	b.request(t, "DELETE", "/api/admin/session", nil, 204)
	b.request(t, "GET", "/api/admin/session", nil, 401)
	b.request(t, "GET", "/api/admin/scope", nil, 401)
	b.request(t, "GET", "/api/threads/"+s.data.Private.ID.String(), nil, 200)
}
