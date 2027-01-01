package review

import (
	"context"

	"github.com/google/uuid"

	content "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
)

func (s *Service) Boards(ctx context.Context, a identity.Actor) (content.BoardList, error) {
	scope, err := s.accounts.Scope(ctx, a)
	if err != nil {
		return content.BoardList{}, err
	}
	return s.subjects.ReviewBoards(ctx, scope)
}

func (s *Service) Queue(ctx context.Context, a identity.Actor, q api.Selection) (api.Page, error) {
	id, err := uuid.Parse(q.BoardID)
	if err != nil || id == uuid.Nil || id.String() != q.BoardID {
		return api.Page{}, api.ErrInvalid
	}
	var out api.Page
	err = s.db.Within(ctx, func(ctx context.Context) error {
		if err := s.board(ctx, a, id); err != nil {
			return err
		}
		var err error
		out, err = s.cases.Queue(ctx, a, id, q)
		return err
	})
	return out, err
}

func (s *Service) Detail(ctx context.Context, a identity.Actor, id uuid.UUID) (api.Detail, error) {
	var out api.Detail
	err := s.db.Within(ctx, func(ctx context.Context) error {
		r, err := s.inspect(ctx, a, id)
		if err != nil {
			return err
		}
		// Closed cases retain history without showing withdrawn content.
		// An independent appeal reviewer needs the exact withdrawn version.
		var title, body, contentKind string
		if r.State == api.Pending || r.State == api.Escalated || (r.State == api.Appealed && a.Is(identity.Admin) && r.WithdrawnBy != a.ID) {
			e, err := s.evidence(ctx, a, r, false)
			if err != nil {
				return err
			}
			title, body, contentKind = e.Title, e.Body, e.ContentKind
		}
		out, err = s.cases.Detail(ctx, a, r)
		if err == nil {
			out.Title, out.Body, out.ContentKind = title, body, contentKind
		}
		return err
	})
	return out, err
}

func (s *Service) Personal(ctx context.Context, a identity.Actor, q api.Selection) (api.PersonalPage, error) {
	if err := s.accounts.CheckSession(ctx, a); err != nil {
		return api.PersonalPage{}, err
	}
	return s.cases.Personal(ctx, a, q)
}
