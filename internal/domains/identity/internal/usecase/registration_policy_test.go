package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

type policyFixture struct {
	registrationStore
	current api.RegistrationSettings
}

func (f *policyFixture) RegistrationPolicy(context.Context) (api.RegistrationSettings, error) {
	return f.current, nil
}

type offlineRelay struct {
	api.Mailer
	check func()
}

func (offlineRelay) MailEnabled() bool { return true }
func (r offlineRelay) MailReady(context.Context) bool {
	r.check()
	return false
}

func TestRegistrationChecksMailBeforeSharingPasswordCapacity(t *testing.T) {
	store := &policyFixture{current: api.RegistrationSettings{Mode: "email", Revision: 1}}
	slots := make(chan struct{}, 1)
	checked := false
	service := Registration{Store: store, PasswordSlots: slots, Mail: offlineRelay{check: func() {
		checked = true
		if len(slots) != 0 {
			t.Error("checking connectivity occupied sign-in capacity")
		}
	}}}
	if _, err := service.SignUp(t.Context(), api.RegistrationRequest{}, ""); !errors.Is(err, api.ErrForbidden) || !checked {
		t.Fatalf("missing mail check %v", err)
	}
	store.current.Mode = "open"
	slots <- struct{}{}
	if _, err := service.SignUp(t.Context(), api.RegistrationRequest{}, ""); !errors.Is(err, api.ErrLimited) {
		t.Fatalf("shared password capacity not enforced: %v", err)
	}
	<-slots
	if _, err := service.SignUp(t.Context(), api.RegistrationRequest{}, ""); !errors.Is(err, api.ErrInvalid) || len(slots) != 0 {
		t.Fatalf("invalid form leaked capacity: %v", err)
	}
}

func TestRegistrationRechecksRevisionEvenWhenModeWasRestored(t *testing.T) {
	store := &policyFixture{current: api.RegistrationSettings{Mode: "open", Revision: 1}}
	service := Registration{Store: store}
	before, err := service.available(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}
	store.current.Revision += 2
	if err := service.recheck(t.Context(), before); !errors.Is(err, api.ErrForbidden) {
		t.Fatalf("accepted obsolete policy: %v", err)
	}
}
