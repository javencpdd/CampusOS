package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type setupStore interface {
	Accounts
	LockBootstrap(context.Context) error
	GrantOwner(context.Context, uuid.UUID) error
}

func BootstrapAdmin(ctx context.Context, database *db.Database, store setupStore, in api.SignUp) (api.Account, error) {
	p, err := prepare(ctx, api.CreateAccount{Kind: api.Admin, Login: in.Login, DisplayName: in.DisplayName, Password: in.Password})
	if err != nil {
		return api.Account{}, err
	}
	var account api.Account
	err = database.Within(ctx, func(ctx context.Context) error {
		if err := store.LockBootstrap(ctx); err != nil {
			return err
		}
		var err error
		account, err = p.insert(ctx, store)
		if err != nil {
			return err
		}
		if err = store.GrantOwner(ctx, account.ID); err != nil {
			return err
		}
		return audit.Record(ctx, database.SQL(ctx), audit.Actor{Kind: "system"}, "identity.bootstrapAdmin", account.ID, account.Revision)
	})
	if err != nil {
		return api.Account{}, err
	}
	return account, nil
}

type authority interface {
	SessionStore
	Scope(context.Context, uuid.UUID, api.Kind) (api.Scope, error)
	LockGrant(context.Context, api.Actor, uuid.UUID) error
}

func Scope(ctx context.Context, s authority, actor api.Actor) (api.Scope, error) {
	if err := Current(ctx, s, actor); err != nil {
		return api.Scope{}, err
	}
	return s.Scope(ctx, actor.ID, actor.Kind)
}

func RequireRole(ctx context.Context, s authority, actor api.Actor, board uuid.UUID) error {
	if err := Current(ctx, s, actor); err != nil {
		return err
	}
	if board == uuid.Nil && !actor.Is(api.Admin) {
		return api.ErrForbidden
	}
	return s.LockGrant(ctx, actor, board)
}
