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
	s := startConfigured(t, func(cfg *config.Config) { cfg.RegistrationOverride = "open" })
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
	s := startConfigured(t, func(cfg *config.Config) { cfg.RegistrationOverride = "open" })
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
	s := startConfigured(t, func(cfg *config.Config) { cfg.RegistrationOverride = "closed"; cfg.SecureCookies = true })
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

const registrationCodePath = "/api/registration/code"

func TestEmailRegistrationProofAndBinding(t *testing.T) {
	s := startRecoverySite(t, true)
	status := response[api.Registration](t, s.guest, "GET", "/api/registration", nil, 200)
	if !status.Open || !status.EmailRequired || !status.Recovery {
		t.Fatal("email registration unavailable with a configured gateway")
	}
	in := api.RegistrationRequest{Login: "new-reader", DisplayName: "新同学", Password: rand.Text()}
	s.guest.request(t, "POST", "/api/accounts", in, 400)
	send := api.RequestRegistrationCode{Address: recoveryAddress}
	s.guest.request(t, "POST", registrationCodePath, send, 204)
	s.guest.request(t, "POST", registrationCodePath, send, 429)
	message := s.receive(t)
	if message.Subject != "CampusOS 注册邮箱验证" {
		t.Fatal("wrong verification purpose")
	}
	s.exec(t, `UPDATE identity.registration_challenges SET issued_at=statement_timestamp()-interval '16 minutes',
		expires_at=statement_timestamp()-interval '1 minute' WHERE id=$1`, message.ID)
	in.Address, in.Code = recoveryAddress, message.code(t)
	s.guest.request(t, "POST", "/api/accounts", in, 400)
	s.guest.request(t, "POST", registrationCodePath, send, 204)
	in.Code = s.receive(t).code(t)
	in.Address = "other@example.test"
	s.guest.request(t, "POST", "/api/accounts", in, 400)
	in.Address = recoveryAddress
	freshLogin := in.Login
	in.Login = s.data.Reader.Login
	s.guest.request(t, "POST", "/api/accounts", in, 409)
	in.Login = freshLogin
	s.exec(t, "ALTER TABLE audit.entries ADD CONSTRAINT fail_verified_signup CHECK(action<>'identity.signUp') NOT VALID")
	s.guest.request(t, "POST", "/api/accounts", in, 503)
	s.exec(t, "ALTER TABLE audit.entries DROP CONSTRAINT fail_verified_signup")
	s.guest.request(t, "GET", "/api/session", nil, 401)
	s.guest.request(t, "POST", "/api/accounts", in, 201)
	contact := response[api.RecoveryStatus](t, s.guest, "GET", contactPath, nil, 200)
	if contact.MaskedAddress != "r***@example.test" {
		t.Fatal("successful registration did not bind the verified email")
	}
	second := newBrowser(t, s.root)
	in.Login = "second-reader"
	second.request(t, "POST", "/api/accounts", in, 400)
	second.request(t, "GET", "/api/session", nil, 401)
}

func TestEmailRegistrationWithNoGateway(t *testing.T) {
	t.Parallel()
	s := start(t)
	guest := newBrowser(t, s.root)
	status := response[api.Registration](t, guest, "GET", "/api/registration", nil, 200)
	if status.Open || !status.EmailRequired || status.Recovery {
		t.Fatal("required email registration must close when mail is unavailable")
	}
	guest.request(t, "POST", registrationCodePath, api.RequestRegistrationCode{Address: recoveryAddress}, 403)
	guest.request(t, "POST", "/api/accounts", api.SignUp{Login: "closed-mail", DisplayName: "用户", Password: rand.Text()}, 403)
}
