package http_test

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/config"
)

func TestSelfRegistrationNeverGrantsAdministrativeIdentity(t *testing.T) {
	t.Parallel()
	s := start(t)
	user := newBrowser(t, s.root)
	user.request(t, "GET", "/api/registration", nil, 200)
	post := api.SignUp{Login: "  Fresh.Reader ", DisplayName: "  新同学  ", Password: rand.Text()}
	user.request(t, "POST", "/api/accounts", map[string]string{
		"login": post.Login, "password": post.Password, "displayName": post.DisplayName, "kind": "admin",
	}, 400)
	for _, invalid := range []api.SignUp{
		{Login: "xy", DisplayName: "同学", Password: post.Password},
		{Login: post.Login, DisplayName: "", Password: post.Password},
		{Login: post.Login, DisplayName: "同学", Password: strings.Repeat("汉", 25)},
		{Login: post.Login, DisplayName: "同学", Password: "short"},
	} {
		user.request(t, "POST", "/api/accounts", invalid, 400)
	}
	body, res := user.request(t, "POST", "/api/accounts", post, 201)
	var session api.Session
	if json.Unmarshal(body, &session) != nil || session.Account.DisplayName != "新同学" || session.Account.Kind != api.User ||
		bytes.Contains(body, []byte(post.Password)) || bytes.Contains(body, []byte("hash")) || bytes.Contains(body, []byte("token")) {
		t.Fatal("invalid user session projection")
	}
	cookies := res.Cookies()
	if len(cookies) != 1 || cookies[0].Name != "campusos_user" || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("registration cookie")
	}
	var ok bool
	if err := s.pool.QueryRow(t.Context(), `SELECT a.login='fresh.reader' AND a.kind='user' AND e.action='identity.signUp'
 FROM identity.accounts a JOIN audit.entries e ON a.id=e.actor_id AND a.id=e.resource_id WHERE a.id=$1`, session.Account.ID).Scan(&ok); err != nil || !ok {
		t.Fatalf("registration audit: %v", err)
	}
	user.request(t, "GET", "/api/threads", nil, 200)
	post.Login = "FRESH.READER"
	user.request(t, "POST", "/api/accounts", post, 409)
	user.request(t, "GET", "/api/session", nil, 200)
	user.request(t, "DELETE", "/api/session", nil, 204)
	user.request(t, "POST", "/api/session", map[string]string{"login": "fresh.reader", "password": post.Password}, 200)
}

func TestRegistrationFailuresAndAtomicSessionReplacement(t *testing.T) {
	t.Parallel()
	s := start(t)
	user := s.signedIn(t, s.data.Author)
	previous := newBrowser(t, s.root)
	uri, _ := url.Parse(s.root + "/api/session")
	previous.client.Jar.SetCookies(uri, user.client.Jar.Cookies(uri))
	post := api.SignUp{Login: "new-account", DisplayName: "第二个账号", Password: rand.Text()}
	s.exec(t, "ALTER TABLE audit.entries ADD CONSTRAINT fail_signup CHECK(action<>'identity.signUp') NOT VALID")
	_, failed := user.request(t, "POST", "/api/accounts", post, 503)
	if len(failed.Cookies()) != 0 {
		t.Fatal("registration changed cookies on rollback")
	}
	user.request(t, "GET", "/api/threads/"+s.data.Private.ID.String(), nil, 200)
	var count int
	if err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM identity.accounts WHERE login=$1", post.Login).Scan(&count); err != nil || count != 0 {
		t.Fatal("partial account")
	}
	s.exec(t, "ALTER TABLE audit.entries DROP CONSTRAINT fail_signup")
	s.exec(t, "ALTER TABLE identity.sessions ADD CONSTRAINT fail_switch CHECK(revoked_at IS NOT NULL) NOT VALID")
	user.request(t, "POST", "/api/session", credentials(s.data.Reader), 503)
	user.request(t, "GET", "/api/threads/"+s.data.Private.ID.String(), nil, 200)
	s.exec(t, "ALTER TABLE identity.sessions DROP CONSTRAINT fail_switch")
	user.request(t, "POST", "/api/accounts", post, 201)
	previous.request(t, "GET", "/api/session", nil, 401)
	user.request(t, "GET", "/api/threads/"+s.data.Private.ID.String(), nil, 404)
}

func TestClosedRegistrationAndSecureCookieOverride(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, func(cfg *config.Config) { cfg.RegistrationClosed = true; cfg.SecureCookies = true })
	b := newBrowser(t, s.root)
	raw, _ := b.request(t, "GET", "/api/registration", nil, 200)
	if !bytes.Contains(raw, []byte(`"open":false`)) {
		t.Fatal("registration incorrectly advertised")
	}
	b.request(t, "POST", "/api/accounts", api.SignUp{Login: "closed", DisplayName: "用户", Password: rand.Text()}, 403)
	_, r := b.request(t, "POST", "/api/session", credentials(s.data.Author), 200)
	if len(r.Cookies()) != 1 || !r.Cookies()[0].Secure {
		t.Fatal("TLS policy ignored")
	}
}
