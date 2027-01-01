// Package review coordinates cross-domain review. It owns no persisted
// business facts and cannot reach a concrete account, case or post store.
package review

import (
	"context"
	"errors"

	"github.com/google/uuid"

	content "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Accounts interface {
	CheckSession(context.Context, identity.Actor) error
	Scope(context.Context, identity.Actor) (identity.Scope, error)
	RequireReviewer(context.Context, identity.Actor, uuid.UUID) error
}
type Subjects interface {
	ReviewBoards(context.Context, identity.Scope) (content.BoardList, error)
	Reportable(context.Context, identity.Actor, string, uuid.UUID) (content.Evidence, error)
	ReviewSubject(context.Context, identity.Actor, uuid.UUID, string, uuid.UUID, bool) (content.Evidence, error)
	SetPublication(context.Context, identity.Actor, content.Evidence, bool) (content.Reference, error)
}
type Cases interface {
	Report(api.Report) (api.Report, error)
	Decision(api.Decision) (api.Decision, error)
	File(context.Context, identity.Actor, api.Subject, string) (api.Version, error)
	Find(context.Context, uuid.UUID, uuid.UUID) (api.Record, error)
	Plan(api.Record, identity.Actor, api.Decision) (api.Transition, error)
	Apply(context.Context, identity.Actor, api.Record, api.Decision, int64) (api.Version, error)
	Queue(context.Context, identity.Actor, uuid.UUID, api.Selection) (api.Page, error)
	Personal(context.Context, identity.Actor, api.Selection) (api.PersonalPage, error)
	Detail(context.Context, identity.Actor, api.Record) (api.Detail, error)
}

type Service struct {
	db        *db.Database
	accounts  Accounts
	directory identity.BoardDirectory
	subjects  Subjects
	cases     Cases
}

func New(database *db.Database, accounts Accounts, directory identity.BoardDirectory, subjects Subjects, cases Cases) *Service {
	return &Service{database, accounts, directory, subjects, cases}
}

func (s *Service) board(ctx context.Context, actor identity.Actor, id uuid.UUID) error {
	if err := s.accounts.RequireReviewer(ctx, actor, id); err != nil {
		return err
	}
	available, err := s.directory.BoardEnabled(ctx, id)
	if err != nil {
		return err
	}
	if !available {
		return api.ErrHidden
	}
	return nil
}

func (s *Service) inspect(ctx context.Context, a identity.Actor, id uuid.UUID) (api.Record, error) {
	r, err := s.cases.Find(ctx, id, a.ID)
	if err != nil {
		return api.Record{}, err
	}
	if err = s.board(ctx, a, r.Subject.BoardID); err != nil {
		return api.Record{}, err
	}
	if r.Conflict(a) {
		return api.Record{}, identity.ErrForbidden
	}
	return r, nil
}

// Match both the immutable subject and the version recorded by the last
// decision. Never apply a stale case to a later edit by its author.
func (s *Service) evidence(ctx context.Context, a identity.Actor, r api.Record, write bool) (content.Evidence, error) {
	t := r.Subject
	e, err := s.subjects.ReviewSubject(ctx, a, t.BoardID, t.Kind, t.ID, write)
	if err != nil {
		return content.Evidence{}, subjectError(err)
	}
	if e.ID != t.ID || e.AuthorID != t.AuthorID || e.BoardID != t.BoardID || e.Kind != t.Kind || e.Revision != r.CurrentRevision() {
		return content.Evidence{}, api.ErrConflict
	}
	withdrawn := r.State == api.Withdrawn || r.State == api.Appealed || r.State == api.Upheld
	if withdrawn == e.Published {
		return content.Evidence{}, api.ErrConflict
	}
	return e, nil
}

func subjectError(err error) error {
	if errors.Is(err, content.ErrNotFound) {
		return api.ErrHidden
	}
	if errors.Is(err, content.ErrConflict) {
		return api.ErrConflict
	}
	return err
}
