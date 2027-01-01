package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

type Sessions interface {
	CheckSession(context.Context, identity.Actor) error
}
type Reader interface {
	ReadThread(context.Context, uuid.UUID, uuid.UUID) (domain.Record, error)
}

func RequireUser(ctx context.Context, sessions Sessions, actor identity.Actor) error {
	if actor.ID == uuid.Nil || actor.SessionID == uuid.Nil {
		return identity.ErrUnauthenticated
	}
	if !actor.Is(identity.User) {
		return identity.ErrForbidden
	}
	return sessions.CheckSession(ctx, actor)
}

func Get(ctx context.Context, sessions Sessions, store Reader, actor identity.Actor, id uuid.UUID) (api.Thread, error) {
	if err := RequireUser(ctx, sessions, actor); err != nil {
		return api.Thread{}, err
	}
	if id == uuid.Nil {
		return api.Thread{}, api.ErrNotFound
	}
	record, err := store.ReadThread(ctx, id, actor.ID)
	if err != nil {
		return api.Thread{}, err
	}
	if record.Post.ID != id || !record.ReadableBy(actor) {
		return api.Thread{}, api.ErrNotFound
	}
	view := record.Post
	view.Visibility = record.Visibility
	view.Mine = record.AuthorID == actor.ID
	return view, nil
}
