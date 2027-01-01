package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/internal/domains/appearance/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Repository interface {
	Packs
	Catalog(context.Context, bool) (api.Catalog, error)
	RequireActive(context.Context, uuid.UUID) error
	Publish(context.Context, uuid.UUID, api.Publish) (api.Reference, error)
	Configure(context.Context, api.Settings) (api.Reference, error)
}
type Service struct {
	DB       *db.Database
	Accounts api.Accounts
	Store    Repository
}

func (s Service) Public(ctx context.Context) (api.Catalog, error) { return s.Store.Catalog(ctx, false) }
func (s Service) Manage(ctx context.Context, a identity.Actor) (api.Catalog, error) {
	var out api.Catalog
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		var err error
		out, err = s.Store.Catalog(ctx, true)
		return err
	})
	if err != nil {
		return api.Catalog{}, err
	}
	return out, nil
}

func (s Service) execute(ctx context.Context, a identity.Actor, operation string, key uuid.UUID, input any, event contract.Name, apply func(context.Context) (api.Reference, error)) (api.Reference, error) {
	if !a.Is(identity.Admin) {
		return api.Reference{}, identity.ErrForbidden
	}
	k := commands.Key{Actor: audit.Actor{ID: a.ID, Kind: string(a.Kind)}, ID: key, Operation: operation}
	out, err := commands.Execute(ctx, s.DB, k, input, event, func(ctx context.Context) error {
		return s.Accounts.RequireOwner(ctx, a)
	}, func(ctx context.Context) (commands.Result, error) {
		result, err := apply(ctx)
		return commands.Result(result), err
	})
	if errors.Is(err, commands.ErrConflict) {
		err = api.ErrConflict
	}
	return api.Reference(out), err
}
func (s Service) Publish(ctx context.Context, a identity.Actor, in api.Publish) (api.Reference, error) {
	id, err := domain.Normalize(&in)
	if err != nil {
		return api.Reference{}, err
	}
	name := contract.AppearanceThemePublished
	if !in.Enabled {
		name = contract.AppearanceThemeDisabled
	}
	return s.execute(ctx, a, "appearance.publish", in.CommandID, in, name, func(ctx context.Context) (api.Reference, error) {
		return s.Store.Publish(ctx, id, in)
	})
}
func (s Service) Configure(ctx context.Context, a identity.Actor, in api.Settings) (api.Reference, error) {
	brand, err := domain.Label(in.Brand)
	if err != nil || in.ExpectedRevision < 1 || in.CommandID == uuid.Nil {
		return api.Reference{}, api.ErrInvalid
	}
	in.Brand = brand
	id, err := domain.ID(in.ThemeID)
	if err != nil {
		return api.Reference{}, err
	}
	return s.execute(ctx, a, "appearance.configure", in.CommandID, in, contract.AppearanceSiteUpdated, func(ctx context.Context) (api.Reference, error) {
		if id != uuid.Nil {
			if err := s.Store.RequireActive(ctx, id); err != nil {
				return api.Reference{}, err
			}
		}
		return s.Store.Configure(ctx, in)
	})
}
