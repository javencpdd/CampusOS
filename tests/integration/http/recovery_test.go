package http_test

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/connectors"
	"github.com/campusos/CampusOS/internal/connectors/api"
	users "github.com/campusos/CampusOS/internal/domains/identity"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
)

const contactPath = "/api/account/recovery"
const verifyContact = contactPath + "/verify"
const confirmContact = contactPath + "/confirm"
const removeContact = contactPath + "/remove"
const recoverPath = "/api/recovery/request"
const resetPath = "/api/recovery/reset"
const mailPath = connections + "/mail"
const recoveryAddress = "reader@example.test"

type testMail struct {
	ID                uuid.UUID
	To, Subject, Text string
	ExpiresAt         time.Time
}

func (m testMail) code(t *testing.T) string {
	t.Helper()
	parts := strings.Split(m.Text, "\n\n")
	if len(parts) != 3 || len(parts[1]) != 43 || m.To != recoveryAddress || m.ID == uuid.Nil || time.Until(m.ExpiresAt) > 16*time.Minute {
		t.Fatal("invalid verification letter")
	}
	return parts[1]
}

type recoverySite struct {
	instance
	relay                *connectors.Module
	reader, guest, admin browser
	inbox                chan testMail
	status               atomic.Int32
}

func startRecovery(t *testing.T) *recoverySite {
	t.Helper()
	return startRecoverySite(t, false)
}

func startRecoverySite(t *testing.T, workers bool) *recoverySite {
	t.Helper()
	token := rand.Text() + rand.Text()
	key := make([]byte, 32)
	rand.Read(key)
	t.Setenv("CAMPUSOS_MAIL_TOKEN_TEST", token)
	t.Setenv("CAMPUSOS_MAIL_SEAL_TEST", base64.RawURLEncoding.EncodeToString(key))
	h := &recoverySite{inbox: make(chan testMail, 10)}
	h.status.Store(202)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "HEAD" && r.URL.Path == "/messages" && r.Header.Get("Authorization") == "Bearer "+token {
			w.WriteHeader(int(h.status.Load()))
			return
		}
		var m testMail
		d := json.NewDecoder(r.Body)
		d.DisallowUnknownFields()
		if d.Decode(&m) != nil || r.Method != "POST" || r.URL.Path != "/messages" || r.Header.Get("Authorization") != "Bearer "+token ||
			r.Header.Get("Idempotency-Key") != m.ID.String() || r.Header.Get("Cookie") != "" {
			t.Error("invalid relay request")
			w.WriteHeader(400)
			return
		}
		h.inbox <- m
		w.WriteHeader(int(h.status.Load()))
	}))
	t.Cleanup(server.Close)
	raw := fmt.Sprintf(`{"url":"%s/messages","credential":"TEST","key":"TEST","idempotent":true}`, server.URL)
	h.instance = startConfigured(t, func(c *config.Config) {
		c.DisableWorkers = !workers
		c.MailRelay = raw
	})
	h.guest = newBrowser(t, h.root)
	h.reader = h.signedIn(t, h.data.Reader)
	h.admin = h.owner(t)
	if workers {
		return h
	}
	d := db.New(h.pool)
	var err error
	h.relay, err = connectors.New(d, users.New(d), nil, nil, "", raw)
	if err != nil {
		t.Fatal(err)
	}
	return h
}
func (h *recoverySite) issue(t *testing.T) {
	t.Helper()
	h.reader.request(t, "POST", verifyContact, identity.VerifyAddress{Address: recoveryAddress, Password: h.data.Reader.Password}, 204)
}
func (h *recoverySite) send(t *testing.T) testMail {
	t.Helper()
	if err := h.relay.DispatchMail(t.Context()); err != nil {
		t.Fatal(err)
	}
	return h.receive(t)
}
func (h *recoverySite) receive(t *testing.T) testMail {
	t.Helper()
	select {
	case m := <-h.inbox:
		return m
	case <-time.After(8 * time.Second):
		t.Fatal("expected a message")
		return testMail{}
	}
}
func (h *recoverySite) history(t *testing.T) []api.MailRecord {
	t.Helper()
	return response[api.MailQueue](t, h.admin, "GET", mailPath, nil, 200).Items
}
func (h *recoverySite) bind(t *testing.T) {
	t.Helper()
	h.issue(t)
	msg := h.send(t)
	h.reader.request(t, "POST", confirmContact, identity.ConfirmAddress{Address: recoveryAddress, Code: msg.code(t)}, 204)
}
func (h *recoverySite) requestReset(t *testing.T, login string) {
	t.Helper()
	raw, res := h.guest.request(t, "POST", recoverPath, identity.Recover{Login: login}, 204)
	if len(raw) != 0 || res.Header.Get("Set-Cookie") != "" {
		t.Fatal("public recovery disclosed account status")
	}
}

func TestRecoveryVerificationAndSessionRevocation(t *testing.T) {
	h := startRecovery(t)
	other := h.signedIn(t, h.data.Reader)
	author := h.signedIn(t, h.data.Author)
	h.guest.request(t, "GET", contactPath, nil, 401)
	h.admin.request(t, "GET", contactPath, nil, 401)
	h.reader.request(t, "GET", mailPath, nil, 401)
	h.reader.request(t, "POST", verifyContact, identity.VerifyAddress{Address: recoveryAddress, Password: "incorrect"}, 403)
	h.reader.request(t, "POST", verifyContact, identity.VerifyAddress{Address: "invalid", Password: h.data.Reader.Password}, 400)
	h.requestReset(t, h.data.Reader.Login)
	h.requestReset(t, h.data.Admin.Login)
	h.requestReset(t, "not-registered")
	if rows := h.history(t); len(rows) != 0 {
		t.Fatal("unexpected request", rows)
	}
	h.issue(t)
	h.reader.request(t, "POST", verifyContact, identity.VerifyAddress{Address: recoveryAddress, Password: h.data.Reader.Password}, 429)
	msg := h.send(t)
	check := identity.ConfirmAddress{Address: recoveryAddress, Code: msg.code(t)}
	h.guest.request(t, "POST", resetPath, identity.Reset{Code: check.Code, Password: rand.Text()}, 400)
	author.request(t, "POST", confirmContact, check, 400)
	h.reader.request(t, "POST", confirmContact, identity.ConfirmAddress{Address: "another@example.test", Code: check.Code}, 400)
	h.reader.request(t, "POST", confirmContact, check, 204)
	h.reader.request(t, "POST", confirmContact, check, 400)
	current := response[identity.RecoveryStatus](t, h.reader, "GET", contactPath, nil, 200)
	if !current.Available || current.MaskedAddress != "r***@example.test" {
		t.Fatal("incorrect contact")
	}
	h.requestReset(t, h.data.Reader.Login)
	h.requestReset(t, h.data.Reader.Login)
	if len(h.history(t)) != 2 {
		t.Fatal("duplicate recovery")
	}
	reset := identity.Reset{Code: h.send(t).code(t), Password: rand.Text()}
	h.reader.request(t, "POST", confirmContact, identity.ConfirmAddress{Address: recoveryAddress, Code: reset.Code}, 400)
	h.guest.request(t, "POST", resetPath, identity.Reset{Code: reset.Code, Password: "short"}, 400)
	if got := simultaneous(t, h.guest, "POST", resetPath, reset, reset); !slices.Equal(got, []int{204, 400}) {
		t.Fatal(got)
	}
	h.guest.request(t, "POST", resetPath, reset, 400)
	for _, client := range []browser{other, h.reader, h.guest} {
		client.request(t, "GET", "/api/session", nil, 401)
	}
	h.admin.request(t, "GET", "/api/admin/session", nil, 200)
	author.request(t, "GET", "/api/session", nil, 200)
	h.reader.request(t, "POST", "/api/session", credentials(h.data.Reader), 401)
	h.reader.request(t, "POST", "/api/session", map[string]string{"login": h.data.Reader.Login, "password": reset.Password}, 200)
	var count int
	err := h.pool.QueryRow(t.Context(), `SELECT count(*) FROM audit.entries WHERE action='identity.resetPassword' AND actor_id=$1`, h.data.Reader.Account.ID).Scan(&count)
	if err != nil || count != 1 {
		t.Fatal(count, err)
	}
}

func TestRecoveryRelayRetryAndErasure(t *testing.T) {
	h := startRecovery(t)
	h.issue(t)
	var sealed []byte
	if err := h.pool.QueryRow(t.Context(), `SELECT sealed FROM connectors.mail_queue`).Scan(&sealed); err != nil || len(sealed) == 0 || bytes.Contains(sealed, []byte(recoveryAddress)) {
		t.Fatal("unexpected spool")
	}
	h.status.Store(503)
	first := h.send(t)
	if bytes.Contains(sealed, []byte(first.code(t))) {
		t.Fatal("code stored in clear")
	}
	h.status.Store(202)
	h.exec(t, "UPDATE connectors.mail_queue SET available_at=clock_timestamp()")
	if got := h.send(t); got != first {
		t.Fatal("unstable idempotency key or message")
	}
	list := h.history(t)
	if len(list) != 1 || list[0].Attempts != 2 || list[0].State != "accepted" {
		t.Fatal(list)
	}
	if err := h.relay.DispatchMail(t.Context()); !errors.Is(err, events.ErrEmpty) {
		t.Fatal(err)
	}
	var private bool
	if err := h.pool.QueryRow(t.Context(), "SELECT sealed IS NOT NULL FROM connectors.mail_queue").Scan(&private); err != nil || private {
		t.Fatal("finished spool retained ciphertext")
	}
	body, _ := h.admin.request(t, "GET", mailPath, nil, 200)
	if bytes.Contains(body, []byte(recoveryAddress)) || bytes.Contains(body, []byte(first.code(t))) {
		t.Fatal("mail metadata disclosed secrets")
	}
}
