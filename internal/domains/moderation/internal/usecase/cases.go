package usecase

import (
	"context"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/db"
)

// These operations are called only by the review workflow, which holds
// current account, scope and subject checks in the same transaction.
type Cases interface {
	File(context.Context, identity.Actor, api.Subject, string) (api.Version, error)
	Apply(context.Context, identity.Actor, api.Record, api.Decision, api.State, int64) (api.Version, error)
}

func File(ctx context.Context, database *db.Database, store Cases, a identity.Actor, s api.Subject, reason string) (api.Version, error) {
	if !database.InTransaction(ctx) || !a.Is(identity.User) || a.ID == s.AuthorID {
		return api.Version{}, identity.ErrForbidden
	}
	if s.ID == uuid.Nil || s.BoardID == uuid.Nil || s.AuthorID == uuid.Nil || s.Revision < 1 {
		return api.Version{}, api.ErrInvalid
	}
	reason, err := domain.Reason(reason)
	if err != nil {
		return api.Version{}, err
	}
	return store.File(ctx, a, s, reason)
}

// An appeal comes from the author of the withdrawn version. No user input
// may select a different author, target or state transition.
func Apply(ctx context.Context, database *db.Database, store Cases, a identity.Actor, r api.Record, in api.Decision, revision int64) (api.Version, error) {
	if !database.InTransaction(ctx) {
		return api.Version{}, identity.ErrForbidden
	}
	reason, err := domain.Reason(in.Reason)
	if err != nil {
		return api.Version{}, err
	}
	in.Reason = reason
	if in.Action == "appeal" {
		if !a.Is(identity.User) || a.ID != r.Subject.AuthorID {
			return api.Version{}, api.ErrHidden
		}
		if r.State != api.Withdrawn || in.ExpectedRevision != r.Revision || revision != r.CurrentRevision() {
			return api.Version{}, api.ErrConflict
		}
		return store.Apply(ctx, a, r, in, api.Appealed, revision)
	}
	plan, err := domain.Decide(r, a, in)
	if err != nil {
		return api.Version{}, err
	}
	want := plan.ExpectedTargetRevision
	if plan.ChangeVisibility {
		want++
	}
	if revision != want {
		return api.Version{}, api.ErrConflict
	}
	return store.Apply(ctx, a, r, in, plan.State, revision)
}
