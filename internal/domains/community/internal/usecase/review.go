package usecase

import (
	"context"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/platform/observability/trace"
)

type ReviewStore interface {
	Subject(context.Context, string, uuid.UUID, bool) (api.Evidence, error)
	SetPublication(context.Context, api.Evidence, bool) (api.Reference, error)
}
type Reviewer interface {
	RequireReviewer(context.Context, identity.Actor, uuid.UUID) error
}

func SetPublication(ctx context.Context, database *db.Database, auth Reviewer, store ReviewStore, actor identity.Actor, e api.Evidence, publish bool) (api.Reference, error) {
	if !database.InTransaction(ctx) || !actor.Is(identity.Admin) {
		return api.Reference{}, identity.ErrForbidden
	}
	if err := auth.RequireReviewer(ctx, actor, e.BoardID); err != nil {
		return api.Reference{}, err
	}
	if publish == e.Published {
		return api.Reference{}, api.ErrConflict
	}
	ref, err := store.SetPublication(ctx, e, publish)
	if err != nil {
		return api.Reference{}, err
	}
	event := contract.CommunityThreadWithdrawn
	action := "community.withdrawThread"
	if publish {
		event, action = contract.CommunityThreadRestored, "community.restoreThread"
	}
	if e.Kind == "reply" {
		event, action = contract.CommunityReplyWithdrawn, "community.withdrawReply"
		if publish {
			event, action = contract.CommunityReplyRestored, "community.restoreReply"
		}
	}
	tx := database.SQL(ctx)
	if err = audit.Record(ctx, tx, audit.Actor{Kind: string(actor.Kind), ID: actor.ID}, action, ref.ID, ref.Revision); err != nil {
		return api.Reference{}, err
	}
	if err = events.Append(ctx, tx, event, ref.ID, ref.Revision, trace.Correlation(ctx)); err != nil {
		return api.Reference{}, err
	}
	return ref, nil
}
