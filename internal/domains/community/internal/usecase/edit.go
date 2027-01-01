package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Editor interface {
	Creator
	LockEditable(context.Context, uuid.UUID, uuid.UUID) (uuid.UUID, error)
	EditPost(context.Context, uuid.UUID, uuid.UUID, api.EditPost) (api.Reference, error)
	ReplaceTags(context.Context, uuid.UUID, []domain.Tag) error
}
type PostWriter struct {
	DB    *db.Database
	Users interface {
		Sessions
		identity.PersonalChecker
	}
	Store Editor
}

func (w PostWriter) authorize(ctx context.Context, actor identity.Actor, personal bool) error {
	if personal {
		return w.Users.CheckPersonal(ctx, actor, identity.MineWrite)
	}
	return RequireUser(ctx, w.Users, actor)
}
func postKey(a identity.Actor, cmd uuid.UUID, op string, personal bool) commands.Key {
	k := commands.Key{Actor: audit.Actor{Kind: string(a.Kind), ID: a.ID}, ID: cmd, Operation: "community." + op}
	if personal && a.Personal != nil {
		k.Namespace = a.Personal.GrantRef
	}
	return k
}

func (w PostWriter) Edit(ctx context.Context, a identity.Actor, id uuid.UUID, in api.EditPost, personal bool) (api.Reference, error) {
	if !a.Is(identity.User) {
		return api.Reference{}, identity.ErrForbidden
	}
	if id == uuid.Nil || in.CommandID == uuid.Nil || in.ExpectedRevision < 1 || in.ExpectedRevision > 1<<53-1 || (in.Title == nil && in.Body == nil && in.Tags == nil) {
		return api.Reference{}, api.ErrInvalid
	}
	// Validate exactly the supplied fields. The command digest uses the raw
	// input, so omitted fields and an explicit clear are distinct.
	patch := in
	if in.Title != nil {
		title, err := domain.Title(*in.Title)
		if err != nil {
			return api.Reference{}, err
		}
		patch.Title = &title
	}
	if in.Body != nil {
		body, err := domain.Body(*in.Body)
		if err != nil {
			return api.Reference{}, err
		}
		patch.Body = &body
	}
	var tags []domain.Tag
	if in.Tags != nil {
		var err error
		if tags, err = domain.Tags(*in.Tags); err != nil {
			return api.Reference{}, err
		}
	}
	input := struct {
		ID    uuid.UUID
		Patch api.EditPost
	}{id, in}
	result, err := commands.Execute(ctx, w.DB, postKey(a, in.CommandID, "editPost", personal), input, contract.CommunityThreadUpdated, func(tx context.Context) error {
		if err := w.authorize(tx, a, personal); err != nil {
			return err
		}
		board, err := w.Store.LockEditable(tx, id, a.ID)
		if err != nil {
			return err
		}
		if personal && !a.Personal.Resources.Boards.Allows(board) {
			return api.ErrNotFound
		}
		return nil
	}, func(tx context.Context) (commands.Result, error) {
		ref, err := w.Store.EditPost(tx, id, a.ID, patch)
		if err == nil && in.Tags != nil {
			err = w.Store.ReplaceTags(tx, id, tags)
		}
		return commands.Result{ID: ref.ID, Revision: ref.Revision}, err
	})
	if errors.Is(err, commands.ErrConflict) {
		err = api.ErrConflict
	}
	return api.Reference{ID: result.ID, Revision: result.Revision}, err
}
