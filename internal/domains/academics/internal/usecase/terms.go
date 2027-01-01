package usecase

import (
	"context"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/academics/api"
	"github.com/campusos/CampusOS/internal/domains/academics/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/commands"
)

func (s Service) Catalog(ctx context.Context, a identity.Actor) (api.Catalog, error) {
	var out api.Catalog
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if a.Is(identity.Admin) {
			if err := s.Accounts.RequireOwner(ctx, a); err != nil {
				return err
			}
		} else if err := s.user(ctx, a); err != nil {
			return err
		}
		terms, err := s.Store.Terms(ctx)
		if err != nil {
			return err
		}
		out = api.Catalog{Today: s.today(), Terms: terms}
		return nil
	})
	if err != nil {
		return api.Catalog{}, err
	}
	return out, nil
}

func (s Service) Manage(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Manage) (api.Reference, error) {
	if !a.Is(identity.Admin) {
		return api.Reference{}, identity.ErrForbidden
	}
	if in.CommandID == uuid.Nil || in.ExpectedRevision < 0 || (id == uuid.Nil) != (in.ExpectedRevision == 0) {
		return api.Reference{}, api.ErrInvalid
	}
	rules, err := domain.Normalize(in.Rules)
	if err != nil {
		return api.Reference{}, err
	}
	in.Rules = rules
	operation, name := "createTerm", contract.AcademicsTermCreated
	if id != uuid.Nil {
		operation, name = "updateTerm", contract.AcademicsTermUpdated
	}
	payload := struct {
		ID uuid.UUID
		api.Manage
	}{id, in}
	return result(commands.Execute(ctx, s.DB, key(a, in.CommandID, operation), payload, name, func(ctx context.Context) error {
		return s.Accounts.RequireOwner(ctx, a)
	}, func(ctx context.Context) (commands.Result, error) {
		if id != uuid.Nil {
			previous, err := s.Store.Term(ctx, id, true)
			if err != nil {
				return commands.Result{}, err
			}
			if previous.Revision != in.ExpectedRevision {
				return commands.Result{}, api.ErrConflict
			}
			if previous.StartsOn != in.StartsOn || previous.Weeks > in.Weeks {
				fits, err := s.Store.Fits(ctx, id, in.StartsOn, in.Weeks)
				if err != nil {
					return commands.Result{}, err
				}
				if !fits {
					return commands.Result{}, api.ErrRange
				}
			}
		}
		v, err := s.Store.SaveTerm(ctx, id, in)
		return commands.Result(v), err
	}))
}
