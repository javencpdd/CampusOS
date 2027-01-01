package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	review "github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/domains/publishing/api"
	"github.com/campusos/CampusOS/internal/domains/publishing/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Repository interface {
	Document(context.Context, api.Version) ([]api.Block, error)
	Files(context.Context, uuid.UUID) ([]domain.Link, error)
	Save(context.Context, api.Version, []api.Block, []domain.Link) error
}
type Service struct {
	DB       *db.Database
	Accounts api.Accounts
	Forum    api.Community
	Cases    api.Cases
	Reviews  api.Reviews
	Library  api.Library
	Store    Repository
}

func translate(err error) error {
	switch {
	case errors.Is(err, commands.ErrConflict), errors.Is(err, forum.ErrConflict), errors.Is(err, assets.ErrConflict), errors.Is(err, review.ErrConflict):
		return api.ErrConflict
	case errors.Is(err, forum.ErrNotFound), errors.Is(err, assets.ErrNotFound), errors.Is(err, review.ErrHidden):
		return api.ErrHidden
	case errors.Is(err, forum.ErrInvalid), errors.Is(err, assets.ErrInvalid), errors.Is(err, review.ErrInvalid):
		return api.ErrInvalid
	default:
		return err
	}
}

type action struct {
	id, command uuid.UUID
	input       any
	document    api.Manuscript
	operation   string
	event       contract.Name
	check       func(context.Context) error
	project     func(context.Context, string) (forum.Reference, error)
}

func (s Service) Create(ctx context.Context, a identity.Actor, in api.Create) (api.Version, error) {
	in.Title = strings.TrimSpace(in.Title)
	op := action{command: in.CommandID, input: in, document: in.Manuscript, operation: "publishing.publish", event: contract.PublishingArticlePublished}
	op.check = func(ctx context.Context) error {
		if in.BoardID == uuid.Nil {
			return api.ErrInvalid
		}
		return s.Forum.CheckBoard(ctx, in.BoardID)
	}
	op.project = func(ctx context.Context, body string) (forum.Reference, error) {
		return s.Forum.Project(ctx, a, forum.Projection{Kind: forum.Article, BoardID: in.BoardID, Title: in.Title, Body: body, Visibility: forum.Visibility(in.Visibility)})
	}
	return s.commit(ctx, a, op)
}

func (s Service) Revise(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Revise) (api.Version, error) {
	if id == uuid.Nil || in.ExpectedRevision < 1 {
		return api.Version{}, api.ErrInvalid
	}
	in.Title = strings.TrimSpace(in.Title)
	payload := struct {
		ID uuid.UUID
		api.Revise
	}{id, in}
	op := action{id: id, command: in.CommandID, input: payload, document: in.Manuscript, operation: "publishing.revise", event: contract.PublishingArticleRevised}
	op.check = func(ctx context.Context) error { return s.Forum.LockOwned(ctx, a, id, forum.Article) }
	op.project = func(ctx context.Context, body string) (forum.Reference, error) {
		// The current thread is locked before checking open cases. New
		// complaints must acquire that same lock and revalidate the version.
		blocked, err := s.Cases.InReview(ctx, id)
		if err != nil {
			return forum.Reference{}, err
		}
		if blocked {
			return forum.Reference{}, api.ErrConflict
		}
		return s.Forum.Edit(ctx, a, forum.Edit{Reference: forum.Reference{ID: id, Revision: in.ExpectedRevision}, Kind: forum.Article, Title: in.Title, Body: body})
	}
	return s.commit(ctx, a, op)
}

func (s Service) commit(ctx context.Context, a identity.Actor, op action) (api.Version, error) {
	if !a.Is(identity.User) {
		return api.Version{}, identity.ErrForbidden
	}
	if op.command == uuid.Nil {
		return api.Version{}, api.ErrInvalid
	}
	text, err := domain.Text(op.document)
	if err != nil {
		return api.Version{}, err
	}
	choices, err := domain.Choices(op.document.Files, op.id != uuid.Nil)
	if err != nil {
		return api.Version{}, err
	}
	key := commands.Key{Actor: audit.Actor{ID: a.ID, Kind: string(a.Kind)}, ID: op.command, Operation: op.operation}
	result, err := commands.Execute(ctx, s.DB, key, op.input, op.event, func(ctx context.Context) error {
		if err := s.Accounts.CheckSession(ctx, a); err != nil {
			return err
		}
		return op.check(ctx)
	}, func(ctx context.Context) (commands.Result, error) {
		projection, err := op.project(ctx, text)
		if err != nil {
			return commands.Result{}, err
		}
		v := api.Version{ID: projection.ID, Revision: projection.Revision}
		links, err := s.references(ctx, a, v, choices)
		if err != nil {
			return commands.Result{}, err
		}
		if err = s.Store.Save(ctx, v, op.document.Blocks, links); err != nil {
			return commands.Result{}, err
		}
		return commands.Result{ID: v.ID, Revision: v.Revision}, nil
	})
	return api.Version{ID: result.ID, Revision: result.Revision}, translate(err)
}
