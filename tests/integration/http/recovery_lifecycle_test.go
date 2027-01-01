package http_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/connectors/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

func TestRecoveryCancelAndExpiry(t *testing.T) {
	h := startRecovery(t)
	h.bind(t)
	h.requestReset(t, h.data.Reader.Login)
	msg := h.send(t)
	h.exec(t, `UPDATE identity.challenges SET issued_at=now()-interval '20 min',expires_at=now()-interval '1 min' WHERE id=$1`, msg.ID)
	h.guest.request(t, "POST", resetPath, identity.Reset{Code: msg.code(t), Password: h.data.Reader.Password}, 400)
	h.requestReset(t, h.data.Reader.Login)
	h.reader.request(t, "POST", removeContact, identity.RemoveAddress{Password: "incorrect"}, 403)
	h.reader.request(t, "POST", removeContact, identity.RemoveAddress{Password: h.data.Reader.Password}, 204)
	if err := h.relay.DispatchMail(t.Context()); err != nil {
		t.Fatal(err)
	}
	rows := h.history(t)
	if rows[0].State != "discarded" || len(h.inbox) != 0 {
		t.Fatal("sent after unlink", rows)
	}
	h.requestReset(t, h.data.Reader.Login)
	if len(h.history(t)) != len(rows) {
		t.Fatal("stale contact")
	}
	h.reader.request(t, "GET", "/api/session", nil, 200)
}

func TestRecoveryUnknownAndReview(t *testing.T) {
	h := startRecovery(t)
	h.issue(t)
	h.status.Store(503)
	for range 3 {
		h.exec(t, `UPDATE connectors.mail_queue SET available_at=now()`)
		h.send(t)
	}
	page := response[api.MailQueue](t, h.admin, "GET", mailPath+"?view=open", nil, 200)
	if !page.Available || len(page.Items) != 1 || page.Items[0].State != "unknown" || page.Items[0].Attempts != 3 {
		t.Fatal(page)
	}
	item := page.Items[0]
	record := mailPath + "/" + item.ID.String()
	in := api.Review{Change: connectionChange(item.Revision), Resolution: "retry"}
	h.admin.request(t, "PUT", record, in, 400)
	in.Resolution = "absent"
	h.admin.request(t, "PUT", record, in, 200)
	h.admin.request(t, "PUT", record, in, 200)
	in.CommandID = uuid.New()
	h.admin.request(t, "PUT", record, in, 409)
	if len(h.inbox) != 0 || h.history(t)[0].Resolution != "absent" {
		t.Fatal("unexpected review behavior")
	}
}

func TestRecoveryDisabledAndAtomicQueue(t *testing.T) {
	s := startConfigured(t, pause)
	guest := newBrowser(t, s.root)
	guest.request(t, "POST", recoverPath, identity.Recover{Login: s.data.Reader.Login}, 204)
	user := s.signedIn(t, s.data.Reader)
	if current := response[identity.RecoveryStatus](t, user, "GET", contactPath, nil, 200); current.Available {
		t.Fatal("default relay enabled")
	}
	user.request(t, "POST", verifyContact, identity.VerifyAddress{Address: recoveryAddress, Password: s.data.Reader.Password}, 403)
	h := startRecovery(t)
	h.exec(t, "ALTER TABLE connectors.mail_queue ADD CONSTRAINT fixture_stop CHECK (false)")
	h.reader.request(t, "POST", verifyContact, identity.VerifyAddress{Address: recoveryAddress, Password: h.data.Reader.Password}, 503)
	var count int
	if err := h.pool.QueryRow(t.Context(), "SELECT count(*) FROM identity.challenges").Scan(&count); err != nil || count != 0 {
		t.Fatal("orphaned challenge")
	}
	h.exec(t, "ALTER TABLE connectors.mail_queue DROP CONSTRAINT fixture_stop")
	h.issue(t)
	h.exec(t, "UPDATE connectors.mail_queue SET sealed=repeat('x',100)::bytea")
	if err := h.relay.DispatchMail(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(h.inbox) != 0 || h.history(t)[0].State != "discarded" {
		t.Fatal("invalid spool reached relay")
	}
}
