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

type Interactions interface {
	InteractionTarget(context.Context, string, uuid.UUID) (api.Evidence, error)
	InsertReply(context.Context, uuid.UUID, uuid.UUID, string) (api.Reference, error)
	SetLike(context.Context, uuid.UUID, api.LikeInput) (api.Reference, error)
}
type interaction struct {
	command   uuid.UUID
	operation string
	event     contract.Name
	payload   any
	kind      string
	id        uuid.UUID
	revision  int64
}

func Reply(ctx context.Context, d *db.Database, sessions Sessions, store Interactions, actor identity.Actor, thread uuid.UUID, in api.ReplyInput) (api.Reference, error) {
	input, err := domain.NormalizeReply(in)
	if err != nil || thread == uuid.Nil {
		return api.Reference{}, api.ErrInvalid
	}
	payload := struct {
		Thread uuid.UUID
		Input  api.ReplyInput
	}{thread, input}
	request := interaction{input.CommandID, "community.reply", contract.CommunityReplyPublished, payload, "thread", thread, input.ThreadRevision}
	return interact(ctx, d, sessions, store, actor, request, func(ctx context.Context) (api.Reference, error) {
		return store.InsertReply(ctx, actor.ID, thread, input.Body)
	})
}
func Like(ctx context.Context, d *db.Database, sessions Sessions, store Interactions, actor identity.Actor, in api.LikeInput) (api.Reference, error) {
	if err := domain.CheckLike(in); err != nil {
		return api.Reference{}, err
	}
	request := interaction{in.CommandID, "community.like", contract.CommunityLikeChanged, in, in.TargetKind, in.TargetID, in.TargetRevision}
	return interact(ctx, d, sessions, store, actor, request, func(ctx context.Context) (api.Reference, error) {
		return store.SetLike(ctx, actor.ID, in)
	})
}

func interact(ctx context.Context, d *db.Database, sessions Sessions, store Interactions, a identity.Actor, in interaction, apply func(context.Context) (api.Reference, error)) (api.Reference, error) {
	if !a.Is(identity.User) {
		return api.Reference{}, identity.ErrForbidden
	}
	key := commands.Key{Actor: audit.Actor{Kind: string(a.Kind), ID: a.ID}, Operation: in.operation, ID: in.command}
	var target api.Evidence
	out, err := commands.Execute(ctx, d, key, in.payload, in.event, func(ctx context.Context) error {
		if err := RequireUser(ctx, sessions, a); err != nil {
			return err
		}
		var err error
		target, err = store.InteractionTarget(ctx, in.kind, in.id)
		return err
	}, func(ctx context.Context) (commands.Result, error) {
		if target.Revision != in.revision {
			return commands.Result{}, api.ErrConflict
		}
		ref, err := apply(ctx)
		return commands.Result{ID: ref.ID, Revision: ref.Revision}, err
	})
	if errors.Is(err, commands.ErrConflict) {
		return api.Reference{}, api.ErrConflict
	}
	return api.Reference{ID: out.ID, Revision: out.Revision}, err
}
