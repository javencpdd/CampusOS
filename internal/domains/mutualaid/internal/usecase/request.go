package usecase

import (
	"context"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/mutualaid/api"
	"github.com/campusos/CampusOS/internal/domains/mutualaid/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Repository interface {
	UpdateTargets(context.Context, []forum.NoticeKey) (map[forum.NoticeKey]api.Target, error)
	Insert(context.Context, uuid.UUID, api.Open) error
	Find(context.Context, uuid.UUID) (domain.Record, error)
	Save(context.Context, domain.Record, uuid.UUID, int64) error
}
type Service struct {
	DB       *db.Database
	Store    Repository
	Accounts api.Directory
}

func (s Service) Begin(ctx context.Context, id uuid.UUID, in api.Open) (forum.FeedUpdate, error) {
	if !s.DB.InTransaction(ctx) {
		return forum.FeedUpdate{}, forum.ErrInvalid
	}
	return (domain.Record{State: domain.Open, Revision: 1}).Feed(), s.Store.Insert(ctx, id, in)
}

func (s Service) Describe(ctx context.Context, a identity.Actor, t forum.Activity) (api.Request, error) {
	if !s.DB.InTransaction(ctx) {
		return api.Request{}, forum.ErrInvalid
	}
	r, err := s.Store.Find(ctx, t.ID)
	if err != nil {
		return api.Request{}, err
	}
	if t.Archived != r.Feed().Archived {
		return api.Request{}, forum.ErrConflict
	}
	out := api.Request{ID: r.ID, Category: r.Category, Location: r.Location, State: r.State,
		Revision: r.Revision, ThreadRevision: t.Revision, ChangedAt: r.ChangedAt.UTC(), Actions: r.Actions(a, t.Mine),
		Joined: r.Participant != uuid.Nil && r.Participant == a.ID}
	if r.Participant != uuid.Nil && (t.Mine || out.Joined) {
		names, err := s.Accounts.DisplayNames(ctx, []uuid.UUID{r.Participant})
		if err != nil {
			return api.Request{}, err
		}
		out.Participant = names[r.Participant]
	}
	return out, nil
}

func (s Service) Change(ctx context.Context, a identity.Actor, t forum.Activity, in forum.ActivityChange) (forum.FeedUpdate, error) {
	if !s.DB.InTransaction(ctx) {
		return forum.FeedUpdate{}, forum.ErrInvalid
	}
	r, err := s.Store.Find(ctx, t.ID)
	if err != nil {
		return forum.FeedUpdate{}, err
	}
	if r.Revision != in.ExpectedRevision {
		return forum.FeedUpdate{}, forum.ErrConflict
	}
	next, err := r.Next(a, t.Mine, in.Action)
	if err != nil {
		return forum.FeedUpdate{}, err
	}
	// Only the current counterparty may receive this update. A release
	// by the owner must address the participant before the membership clears.
	recipient := t.AuthorID
	if t.Mine {
		recipient = r.Participant
	}
	return next.Feed(), s.Store.Save(ctx, next, recipient, t.Revision)
}
