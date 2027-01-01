package usecase

import (
	"context"

	"golang.org/x/crypto/bcrypt"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Accounts interface {
	InsertAccount(context.Context, api.Kind, string, string, string) (api.Account, error)
}

type registrationStore interface {
	Accounts
	SessionStore
}

// Complete expensive password work before acquiring the write transaction.
type prepared struct {
	kind              api.Kind
	login, name, hash string
}

func prepare(ctx context.Context, in api.CreateAccount) (prepared, error) {
	in, err := domain.NormalizeAccount(in)
	if err != nil {
		return prepared{}, err
	}
	if err = ctx.Err(); err != nil {
		return prepared{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return prepared{}, err
	}
	return prepared{in.Kind, in.Login, in.DisplayName, string(hash)}, nil
}
func (p prepared) insert(ctx context.Context, store Accounts) (api.Account, error) {
	return store.InsertAccount(ctx, p.kind, p.login, p.name, p.hash)
}

func CreateAccount(ctx context.Context, store Accounts, in api.CreateAccount) (api.Account, error) {
	p, err := prepare(ctx, in)
	if err != nil {
		return api.Account{}, err
	}
	return p.insert(ctx, store)
}

func SignUp(ctx context.Context, database *db.Database, store registrationStore, in api.SignUp, previous string) (api.Session, error) {
	p, err := prepare(ctx, api.CreateAccount{Kind: api.User, Login: in.Login, DisplayName: in.DisplayName, Password: in.Password})
	if err != nil {
		return api.Session{}, err
	}
	var session api.Session
	err = database.Within(ctx, func(ctx context.Context) error {
		a, err := p.insert(ctx, store)
		if err != nil {
			return err
		}
		session, err = issueReplacing(ctx, store, a.Actor, previous)
		if err != nil {
			return err
		}
		return audit.Record(ctx, database.SQL(ctx), audit.Actor{Kind: string(api.User), ID: a.ID}, "identity.signUp", a.ID, a.Revision)
	})
	if err != nil {
		return api.Session{}, err
	}
	return session, nil
}
