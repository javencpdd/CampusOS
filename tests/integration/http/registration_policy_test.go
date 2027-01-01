package http_test

import (
	"crypto/rand"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/config"
)

const registrationSettings = "/api/admin/registration"

func registrationChange(mode string, revision int64) api.RegistrationUpdate {
	return api.RegistrationUpdate{CommandID: uuid.New(), ExpectedRevision: revision, Mode: mode}
}

func TestRegistrationPolicyOwnerAndRevision(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	reader := s.signedIn(t, s.data.Reader)
	reviewer := s.withReviewer(t, owner)
	guest := newBrowser(t, s.root)
	change := registrationChange("open", 1)
	for _, b := range []browser{guest, reader} {
		b.request(t, "GET", registrationSettings, nil, 401)
		b.request(t, "PUT", registrationSettings, change, 401)
	}
	reviewer.request(t, "GET", registrationSettings, nil, 403)
	reviewer.request(t, "PUT", registrationSettings, change, 403)
	settings := func() api.RegistrationSettings {
		return response[api.RegistrationSettings](t, owner, "GET", registrationSettings, nil, 200)
	}
	if got := settings(); got.Mode != "email" || got.Open || got.Locked || got.Revision != 1 || got.MailStatus != "unconfigured" {
		t.Fatalf("unexpected initial policy %+v", got)
	}
	owner.request(t, "PUT", registrationSettings, registrationChange("unknown", 1), 400)
	owner.request(t, "PUT", registrationSettings, registrationChange("open", 0), 400)
	s.exec(t, "ALTER TABLE audit.entries ADD CONSTRAINT fail_policy CHECK(action<>'identity.registrationPolicy') NOT VALID")
	owner.request(t, "PUT", registrationSettings, change, 503)
	if settings().Mode != "email" {
		t.Fatal("failed audit allowed a weaker policy")
	}
	s.exec(t, "ALTER TABLE audit.entries DROP CONSTRAINT fail_policy")
	version := response[api.RoleVersion](t, owner, "PUT", registrationSettings, change, 200)
	if version.Revision != 2 || version != response[api.RoleVersion](t, owner, "PUT", registrationSettings, change, 200) {
		t.Fatal("update not idempotent")
	}
	change.Mode = "closed"
	owner.request(t, "PUT", registrationSettings, change, 409)
	owner.request(t, "PUT", registrationSettings, registrationChange("closed", 1), 409)
	if got := settings(); got.Mode != "open" || !got.Open || got.Revision != 2 {
		t.Fatalf("unexpected password registration %+v", got)
	}
	guest.request(t, "POST", registrationCodePath, api.RequestRegistrationCode{Address: recoveryAddress}, 403)
	guest.request(t, "POST", "/api/accounts", api.SignUp{Login: "ordinary", DisplayName: "同学", Password: rand.Text()}, 201)
	owner.request(t, "PUT", registrationSettings, registrationChange("closed", 2), 200)
	guest.request(t, "POST", "/api/accounts", api.SignUp{Login: "another", DisplayName: "同学", Password: rand.Text()}, 403)
	guest.request(t, "GET", "/api/session", nil, 200)
	if status := response[api.Registration](t, guest, "GET", "/api/registration", nil, 200); status.EmailRequired || status.Open {
		t.Fatal("explicit pause confused with unavailable mail")
	}
	owner.request(t, "PUT", registrationSettings, registrationChange("email", 3), 200)
	if got := settings(); got.Mode != "email" || got.Open || got.Revision != 4 {
		t.Fatalf("expected email verification again, got %+v", got)
	}
}

func TestRegistrationOverridesCannotBeRelaxed(t *testing.T) {
	for _, mode := range []string{"email", "closed", "open"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			s := startConfigured(t, func(cfg *config.Config) { cfg.RegistrationOverride = mode })
			owner := s.owner(t)
			p := response[api.RegistrationSettings](t, owner, "GET", registrationSettings, nil, 200)
			if !p.Locked || p.Mode != mode || p.Open != (mode == "open") {
				t.Fatalf("deployment override ignored %+v", p)
			}
			owner.request(t, "PUT", registrationSettings, registrationChange("open", 1), 403)
		})
	}
}

func TestRegistrationUnavailableWhenGatewayOrWorkersStopped(t *testing.T) {
	for _, state := range []string{"stopped", "unreachable"} {
		t.Run(state, func(t *testing.T) {
			s := startRecoverySite(t, state != "stopped")
			s.status.Store(503)
			p := response[api.RegistrationSettings](t, s.admin, "GET", registrationSettings, nil, 200)
			if p.MailStatus != state || p.Open || p.Mode != "email" {
				t.Fatalf("wrong mail status %+v", p)
			}
			public := response[api.Registration](t, s.guest, "GET", "/api/registration", nil, 200)
			if public.Open || !public.EmailRequired || public.Recovery {
				t.Fatal("unavailable mail was advertised")
			}
			s.guest.request(t, "POST", registrationCodePath, api.RequestRegistrationCode{Address: recoveryAddress}, 403)
			s.guest.request(t, "POST", "/api/accounts", api.SignUp{Login: "closed", DisplayName: "同学", Password: rand.Text()}, 403)
			if len(s.history(t)) != 0 {
				t.Fatal("mail queued during outage")
			}
		})
	}
}

func TestRegistrationChangeInvalidatesPendingCodes(t *testing.T) {
	s := startRecoverySite(t, true)
	s.guest.request(t, "POST", registrationCodePath, api.RequestRegistrationCode{Address: recoveryAddress}, 204)
	code := s.receive(t).code(t)
	s.admin.request(t, "PUT", registrationSettings, registrationChange("closed", 1), 200)
	s.admin.request(t, "PUT", registrationSettings, registrationChange("email", 2), 200)
	s.guest.request(t, "POST", "/api/accounts", api.RegistrationRequest{
		Login: "old-code", DisplayName: "同学", Password: rand.Text(), Address: recoveryAddress, Code: code,
	}, 400)
}
