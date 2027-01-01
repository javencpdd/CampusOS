package usecase

import (
	"context"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/google/uuid"
)

func (s Personal) Settings(ctx context.Context, a api.Actor) (api.PersonalSettings, error) {
	var out api.PersonalSettings
	err := s.DB.Within(ctx, func(tx context.Context) error {
		if err := RequireRole(tx, s.Store, a, uuid.Nil); err != nil {
			return err
		}
		p, err := s.Store.PersonalPolicy(tx)
		if err != nil {
			return err
		}
		out, err = s.Store.PersonalStats(tx, p)
		return err
	})
	return out, err
}

func (s Personal) Configure(ctx context.Context, a api.Actor, in api.PersonalUpdate) (api.RoleVersion, error) {
	if !domain.ValidBudget(in) {
		return api.RoleVersion{}, api.ErrInvalid
	}
	return s.command(ctx, a, in.CommandID, "personalPolicy", contract.IdentityPersonalUpdated, in,
		func(tx context.Context) error { return RequireRole(tx, s.Store, a, uuid.Nil) },
		func(tx context.Context) (api.RoleVersion, error) { return s.Store.UpdatePersonal(tx, in) })
}

func (s Personal) Emergency(ctx context.Context, a api.Actor, target uuid.UUID, in api.EmergencyRevoke) (api.RoleVersion, error) {
	switch in.Reason {
	case "lost-device", "suspected-leak", "member-request":
	default:
		return api.RoleVersion{}, api.ErrInvalid
	}
	if target == uuid.Nil || in.CommandID == uuid.Nil {
		return api.RoleVersion{}, api.ErrInvalid
	}
	if !a.Is(api.Admin) {
		return api.RoleVersion{}, api.ErrForbidden
	}
	if err := s.reauthenticate(ctx, a, in.Password); err != nil {
		return api.RoleVersion{}, err
	}
	return s.command(ctx, a, in.CommandID, "emergencyRevoke", contract.IdentityPersonalRevoked, struct {
		Target uuid.UUID
		Reason string
	}{target, in.Reason},
		func(tx context.Context) error {
			if err := RequireRole(tx, s.Store, a, uuid.Nil); err != nil {
				return err
			}
			return s.Store.LockPersonalAccount(tx, target)
		}, func(tx context.Context) (api.RoleVersion, error) {
			ref, err := s.Store.RevokePersonal(tx, target)
			if err != nil {
				return ref, err
			}
			return ref, audit.Record(tx, s.DB.SQL(tx), audit.Actor{Kind: "admin", ID: a.ID}, "identity.emergency."+in.Reason, target, ref.Revision)
		})
}
