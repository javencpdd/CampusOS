package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type SessionStore interface {
	Credentials(context.Context, api.Kind, string) (api.Account, []byte, error)
	Issue(context.Context, api.Actor, domain.Digest, time.Duration) (api.Session, error)
	Resolve(context.Context, api.Kind, domain.Digest) (api.Session, error)
	Revoke(context.Context, api.Kind, domain.Digest) error
	Current(context.Context, api.Actor) error
}

// Compare one bcrypt hash even when the account is absent or disabled.
var missingHash = sync.OnceValues(func() ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(rand.Text()), bcrypt.DefaultCost)
})

func SignIn(ctx context.Context, database *db.Database, store SessionStore, kind api.Kind, login, password, previous string) (api.Session, error) {
	lifetime := domain.SessionLifetime(kind)
	if lifetime == 0 || len(password) > 72 || len(login) > 120 {
		return api.Session{}, api.ErrUnauthenticated
	}
	a, hash, err := store.Credentials(ctx, kind, domain.NormalizeLogin(login))
	if err != nil {
		if !errors.Is(err, api.ErrUnauthenticated) {
			return api.Session{}, err
		}
		hash, err = missingHash()
		if err != nil {
			return api.Session{}, err
		}
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil || !a.Is(kind) {
		return api.Session{}, api.ErrUnauthenticated
	}
	if err := ctx.Err(); err != nil {
		return api.Session{}, err
	}
	var session api.Session
	err = database.Within(ctx, func(ctx context.Context) error {
		var err error
		session, err = issueReplacing(ctx, store, a.Actor, previous)
		return err
	})
	if err != nil {
		return api.Session{}, err
	}
	return session, nil
}

func issueReplacing(ctx context.Context, store SessionStore, actor api.Actor, previous string) (api.Session, error) {
	if previous != "" {
		if err := Revoke(ctx, store, actor.Kind, previous); err != nil {
			return api.Session{}, err
		}
	}
	token, digest := domain.NewToken()
	session, err := store.Issue(ctx, actor, digest, domain.SessionLifetime(actor.Kind))
	if err != nil {
		return api.Session{}, err
	}
	session.Token = token
	return session, nil
}

func Resolve(ctx context.Context, store SessionStore, kind api.Kind, token string) (api.Session, error) {
	digest, err := domain.TokenDigest(token)
	if err != nil || domain.SessionLifetime(kind) == 0 {
		return api.Session{}, api.ErrUnauthenticated
	}
	return store.Resolve(ctx, kind, digest)
}

func Revoke(ctx context.Context, store SessionStore, kind api.Kind, token string) error {
	digest, err := domain.TokenDigest(token)
	if err != nil || domain.SessionLifetime(kind) == 0 {
		return nil
	}
	return store.Revoke(ctx, kind, digest)
}

func Current(ctx context.Context, store SessionStore, a api.Actor) error {
	if a.Personal != nil || a.SessionID == uuid.Nil || !a.Is(a.Kind) || domain.SessionLifetime(a.Kind) == 0 {
		return api.ErrUnauthenticated
	}
	return store.Current(ctx, a)
}
