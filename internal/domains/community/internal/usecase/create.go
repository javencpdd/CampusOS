package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/commands"
)

type Creator interface {
	CheckBoard(context.Context, uuid.UUID) error
	InsertThread(context.Context, uuid.UUID, api.NewThread) (api.Reference, error)
}

func (w PostWriter) Create(ctx context.Context, actor identity.Actor, in api.NewThread, personal bool) (api.Reference, error) {
	if !actor.Is(identity.User) {
		return api.Reference{}, identity.ErrForbidden
	}
	input, err := domain.Normalize(in)
	if err != nil {
		return api.Reference{}, err
	}
	if input.CommandID == uuid.Nil {
		return api.Reference{}, api.ErrInvalid
	}
	tags, err := domain.Tags(in.Tags)
	if err != nil {
		return api.Reference{}, err
	}
	key := postKey(actor, input.CommandID, "publishThread", personal)
	result, err := commands.Execute(ctx, w.DB, key, in, contract.CommunityThreadPublished, func(ctx context.Context) error {
		if err := w.authorize(ctx, actor, personal); err != nil {
			return err
		}
		if personal {
			if !actor.Personal.Resources.CreatePosts {
				return identity.ErrForbidden
			}
			if !actor.Personal.Resources.Boards.Allows(input.BoardID) {
				return api.ErrNotFound
			}
		}
		return w.Store.CheckBoard(ctx, input.BoardID)
	}, func(ctx context.Context) (commands.Result, error) {
		ref, err := w.Store.InsertThread(ctx, actor.ID, input)
		if err == nil && len(tags) > 0 {
			err = w.Store.ReplaceTags(ctx, ref.ID, tags)
		}
		return commands.Result{ID: ref.ID, Revision: ref.Revision}, err
	})
	if errors.Is(err, commands.ErrConflict) {
		return api.Reference{}, api.ErrConflict
	}
	return api.Reference{ID: result.ID, Revision: result.Revision}, err
}
