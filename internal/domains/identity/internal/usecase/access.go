package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type accessStore interface {
	authority
	Accounts
	Bindings(context.Context) (api.Bindings, error)
	SetRole(context.Context, uuid.UUID, api.RoleChange, api.Kind) (api.RoleVersion, error)
}

func Bindings(ctx context.Context, database *db.Database, store accessStore, actor api.Actor) (api.Bindings, error) {
	var list api.Bindings
	err := database.Within(ctx, func(ctx context.Context) error {
		if err := RequireRole(ctx, store, actor, uuid.Nil); err != nil {
			return err
		}
		var err error
		list, err = store.Bindings(ctx)
		return err
	})
	return list, err
}

func SetRole(ctx context.Context, database *db.Database, store accessStore, boards api.BoardDirectory, actor api.Actor, input api.RoleChange) (api.RoleVersion, error) {
	if !actor.Is(api.Admin) {
		return api.RoleVersion{}, api.ErrForbidden
	}
	in, kind, err := domain.NormalizeChange(input)
	if err != nil {
		return api.RoleVersion{}, err
	}
	key := commands.Key{Actor: audit.Actor{Kind: string(actor.Kind), ID: actor.ID}, Operation: "identity.setRole", ID: in.CommandID}
	name := contract.IdentityRoleRevoked
	if in.Active {
		name = contract.IdentityRoleGranted
	}
	result, err := commands.Execute(ctx, database, key, in, name, func(ctx context.Context) error {
		if err := RequireRole(ctx, store, actor, uuid.Nil); err != nil {
			return err
		}
		if in.Active {
			ok, err := boards.BoardEnabled(ctx, in.BoardID)
			if err != nil {
				return err
			}
			if !ok {
				return api.ErrUnavailableTarget
			}
		}
		return nil
	}, func(ctx context.Context) (commands.Result, error) {
		ref, err := store.SetRole(ctx, actor.ID, in, kind)
		return commands.Result{ID: ref.ID, Revision: ref.Revision}, err
	})
	if errors.Is(err, commands.ErrConflict) {
		return api.RoleVersion{}, api.ErrConflict
	}
	return api.RoleVersion{ID: result.ID, Revision: result.Revision}, err
}

// A separate administrator starts with no authority. Credentials never
// participate in idempotency receipts, audit data or outbox records.
func ProvisionAdmin(ctx context.Context, database *db.Database, store accessStore, actor api.Actor, input api.SignUp) (api.Account, error) {
	if err := RequireRole(ctx, store, actor, uuid.Nil); err != nil {
		return api.Account{}, err
	}
	p, err := prepare(ctx, api.CreateAccount{Kind: api.Admin, Login: input.Login, DisplayName: input.DisplayName, Password: input.Password})
	if err != nil {
		return api.Account{}, err
	}
	var account api.Account
	err = database.Within(ctx, func(ctx context.Context) error {
		if err := RequireRole(ctx, store, actor, uuid.Nil); err != nil {
			return err
		}
		var err error
		account, err = p.insert(ctx, store)
		if err != nil {
			return err
		}
		return audit.Record(ctx, database.SQL(ctx), audit.Actor{Kind: string(actor.Kind), ID: actor.ID}, "identity.provisionAdmin", account.ID, account.Revision)
	})
	if err != nil {
		return api.Account{}, err
	}
	return account, nil
}
