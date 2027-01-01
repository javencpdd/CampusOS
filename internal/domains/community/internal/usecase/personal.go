package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type PersonalRepository interface {
	PersonalBoards(context.Context, identity.ResourceSet, uuid.UUID) ([]api.Board, error)
	TagChoices(context.Context, []uuid.UUID, string, int) ([]api.TagChoice, error)
	PersonalPosts(context.Context, uuid.UUID, api.PostSelection, paging.Position, []uuid.UUID) ([]api.LivePost, error)
}
type Personal struct {
	DB    *db.Database
	Users identity.PersonalChecker
	Store PersonalRepository
}

func (s Personal) selection(ctx context.Context, a identity.Actor, in api.PersonalFilter, action string) (api.PostSelection, []api.Board, error) {
	var sel api.PostSelection
	if !s.DB.InTransaction(ctx) {
		return sel, nil, api.ErrInvalid
	}
	if err := s.Users.CheckPersonal(ctx, a, action); err != nil {
		return sel, nil, err
	}
	limit, err := paging.Limit(in.Limit)
	if err != nil {
		return sel, nil, api.ErrInvalid
	}
	filter, err := domain.Select(api.ThreadQuery{BoardID: in.BoardID, Tag: in.Tag})
	if err != nil {
		return sel, nil, err
	}
	boards, err := s.Store.PersonalBoards(ctx, a.Personal.Resources.Boards, filter.BoardID)
	if err != nil {
		return sel, nil, err
	}
	if filter.BoardID != uuid.Nil && len(boards) == 0 {
		return sel, nil, api.ErrNotFound
	}
	sel = api.PostSelection{Limit: limit, Tag: filter.Tag, Mine: action == identity.MineRead, Boards: make([]uuid.UUID, 0, len(boards))}
	for _, b := range boards {
		sel.Boards = append(sel.Boards, b.ID)
	}
	sel.Scope = fmt.Sprintf("posts/%s/%s/%d/%s/%s/%d/%q", a.ID, a.Personal.GrantRef, a.Personal.KeyRevision, action, filter.BoardID, limit, filter.Tag)
	return sel, boards, nil
}

func (s Personal) SearchSelection(ctx context.Context, a identity.Actor, in api.PersonalFilter) (api.PostSelection, error) {
	sel, _, err := s.selection(ctx, a, in, identity.CampusRead)
	return sel, err
}

// Filter candidate IDs before fetching any text. The caller must hold a
// transaction and verify both source and board revisions against its index.
func (s Personal) SearchBatch(ctx context.Context, a identity.Actor, sel api.PostSelection, ids []uuid.UUID) ([]api.LivePost, error) {
	if sel.Mine || !s.DB.InTransaction(ctx) || len(ids) == 0 || len(ids) > 100 {
		return nil, api.ErrInvalid
	}
	if err := s.Users.CheckPersonal(ctx, a, identity.CampusRead); err != nil {
		return nil, err
	}
	for _, id := range sel.Boards {
		if !a.Personal.Resources.Boards.Allows(id) {
			return nil, api.ErrNotFound
		}
	}
	return s.Store.PersonalPosts(ctx, a.ID, sel, paging.Position{}, ids)
}

func (s Personal) List(ctx context.Context, a identity.Actor, in api.PersonalFilter, action string) (api.PostPage, error) {
	out := api.PostPage{Items: []api.PostItem{}}
	if action != identity.CampusRead && action != identity.MineRead {
		return out, identity.ErrForbidden
	}
	err := s.DB.Within(ctx, func(tx context.Context) error {
		sel, _, err := s.selection(tx, a, in, action)
		if err != nil {
			return err
		}
		pos, err := paging.Parse(sel.Scope, in.Cursor)
		if err != nil {
			return api.ErrInvalid
		}
		posts, err := s.Store.PersonalPosts(tx, a.ID, sel, pos, nil)
		if err != nil {
			return err
		}
		for i, p := range posts {
			if i == sel.Limit {
				last := posts[i-1]
				out.NextCursor = paging.Format(sel.Scope, last.CreatedAt, last.ID)
				break
			}
			out.Items = append(out.Items, p.PostItem)
		}
		return nil
	})
	return out, err
}
func (s Personal) Detail(ctx context.Context, a identity.Actor, id uuid.UUID, action string) (api.PostDetail, error) {
	var out api.PostDetail
	if action != identity.CampusRead && action != identity.MineRead {
		return out, identity.ErrForbidden
	}
	err := s.DB.Within(ctx, func(tx context.Context) error {
		sel, _, err := s.selection(tx, a, api.PersonalFilter{}, action)
		if err != nil {
			return err
		}
		posts, err := s.Store.PersonalPosts(tx, a.ID, sel, paging.Position{}, []uuid.UUID{id})
		if err != nil {
			return err
		}
		if len(posts) != 1 {
			return api.ErrNotFound
		}
		out = posts[0].PostDetail
		return nil
	})
	return out, err
}
