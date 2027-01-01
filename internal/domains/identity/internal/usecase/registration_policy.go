package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Registration struct {
	DB             *db.Database
	Store          registrationStore
	Mail           api.Mailer
	Override       string
	DisableWorkers bool
	PasswordSlots  chan struct{}
}

func (s Registration) policy(ctx context.Context) (api.RegistrationSettings, error) {
	p, err := s.Store.RegistrationPolicy(ctx)
	if s.Override != "" {
		p.Mode, p.Locked = s.Override, true
	}
	return p, err
}

func (s Registration) mailStatus(ctx context.Context) string {
	switch {
	case !s.Mail.MailEnabled():
		return "unconfigured"
	case s.DisableWorkers:
		return "stopped"
	case !s.Mail.MailReady(ctx):
		return "unreachable"
	default:
		return "ready"
	}
}

func registrationOpen(mode string, mailReady bool) bool {
	return mode == "open" || mode == "email" && mailReady
}

func (s Registration) Status(ctx context.Context) (api.Registration, error) {
	p, err := s.policy(ctx)
	if err != nil {
		return api.Registration{}, err
	}
	ready := s.mailStatus(ctx) == "ready"
	return api.Registration{Open: registrationOpen(p.Mode, ready),
		EmailRequired: p.Mode == "email", Recovery: ready}, nil
}

func (s Registration) Settings(ctx context.Context, actor api.Actor) (api.RegistrationSettings, error) {
	var p api.RegistrationSettings
	err := s.DB.Within(ctx, func(tx context.Context) error {
		if err := RequireRole(tx, s.Store, actor, uuid.Nil); err != nil {
			return err
		}
		var err error
		p, err = s.policy(tx)
		return err
	})
	if err != nil {
		return api.RegistrationSettings{}, err
	}
	// Never hold a transaction or an authorization lock during network I/O.
	p.MailStatus = s.mailStatus(ctx)
	p.Open = registrationOpen(p.Mode, p.MailStatus == "ready")
	return p, nil
}

func (s Registration) Configure(ctx context.Context, actor api.Actor, in api.RegistrationUpdate) (api.RoleVersion, error) {
	if !actor.Is(api.Admin) || s.Override != "" {
		return api.RoleVersion{}, api.ErrForbidden
	}
	if in.CommandID == uuid.Nil || in.ExpectedRevision < 1 || (in.Mode != "email" && in.Mode != "open" && in.Mode != "closed") {
		return api.RoleVersion{}, api.ErrInvalid
	}
	key := commands.Key{Actor: audit.Actor{Kind: string(actor.Kind), ID: actor.ID}, Operation: "identity.registrationPolicy", ID: in.CommandID}
	result, err := commands.Execute(ctx, s.DB, key, in, contract.IdentityRegistrationUpdated,
		func(tx context.Context) error { return RequireRole(tx, s.Store, actor, uuid.Nil) },
		func(tx context.Context) (commands.Result, error) {
			ref, err := s.Store.UpdateRegistration(tx, in)
			return commands.Result{ID: ref.ID, Revision: ref.Revision}, err
		})
	if errors.Is(err, commands.ErrConflict) {
		return api.RoleVersion{}, api.ErrConflict
	}
	return api.RoleVersion{ID: result.ID, Revision: result.Revision}, err
}

// Check delivery outside the transaction, then lock and recheck the
// exact policy before accepting a code request or creating an account.
func (s Registration) available(ctx context.Context, code bool) (api.RegistrationSettings, error) {
	p, err := s.policy(ctx)
	if err != nil {
		return p, err
	}
	ready := p.Mode == "email" && s.mailStatus(ctx) == "ready"
	if !registrationOpen(p.Mode, ready) || code && !ready {
		return p, api.ErrForbidden
	}
	return p, nil
}

func (s Registration) recheck(ctx context.Context, before api.RegistrationSettings) error {
	p, err := s.policy(ctx)
	if err != nil {
		return err
	}
	if p.Revision != before.Revision || p.Mode != before.Mode {
		return api.ErrForbidden
	}
	return nil
}

func (s Registration) MailActive(ctx context.Context, id uuid.UUID) (bool, error) {
	p, err := s.policy(ctx)
	if err != nil || p.Mode != "email" {
		return false, err
	}
	return s.Store.RegistrationMailActive(ctx, id)
}
