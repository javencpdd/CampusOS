package usecase

import (
	"context"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/secondhand/api"
	"github.com/campusos/CampusOS/internal/domains/secondhand/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Repository interface {
	Insert(context.Context, uuid.UUID, api.Publish) error
	Find(context.Context, uuid.UUID) (api.Listing, error)
	Save(context.Context, uuid.UUID, int64, string) error
}
type Service struct {
	DB    *db.Database
	Store Repository
}

func (s Service) Begin(ctx context.Context, id uuid.UUID, in api.Publish) (forum.FeedUpdate, error) {
	if !s.DB.InTransaction(ctx) {
		return forum.FeedUpdate{}, forum.ErrInvalid
	}
	return domain.Feed(domain.Available, 1), s.Store.Insert(ctx, id, in)
}

func (s Service) Describe(ctx context.Context, t forum.Activity) (api.Listing, error) {
	if !s.DB.InTransaction(ctx) {
		return api.Listing{}, forum.ErrInvalid
	}
	r, err := s.Store.Find(ctx, t.ID)
	if err != nil {
		return api.Listing{}, err
	}
	if t.Archived != domain.Feed(r.State, r.Revision).Archived {
		return api.Listing{}, forum.ErrConflict
	}
	r.ThreadRevision = t.Revision
	r.Actions = domain.Actions(r.State, t.Mine)
	return r, nil
}

func (s Service) Change(ctx context.Context, t forum.Activity, in forum.ActivityChange) (forum.FeedUpdate, error) {
	if !s.DB.InTransaction(ctx) {
		return forum.FeedUpdate{}, forum.ErrInvalid
	}
	if !t.Mine {
		return forum.FeedUpdate{}, identity.ErrForbidden
	}
	r, err := s.Store.Find(ctx, t.ID)
	if err != nil {
		return forum.FeedUpdate{}, err
	}
	if r.Revision != in.ExpectedRevision {
		return forum.FeedUpdate{}, forum.ErrConflict
	}
	next, err := domain.Next(r.State, t.Mine, in.Action)
	if err != nil {
		return forum.FeedUpdate{}, err
	}
	return domain.Feed(next, r.Revision+1), s.Store.Save(ctx, r.ID, r.Revision, next)
}
