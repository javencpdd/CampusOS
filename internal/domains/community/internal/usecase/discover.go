package usecase

import (
	"context"
	"github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s Personal) Boards(ctx context.Context, a identity.Actor, q api.PageQuery) (api.BoardPage, error) {
	out := api.BoardPage{Items: []api.Board{}}
	err := s.DB.Within(ctx, func(tx context.Context) error {
		sel, boards, err := s.selection(tx, a, api.PersonalFilter{PageQuery: q}, identity.PersonalDiscover)
		if err != nil {
			return err
		}
		scope := sel.Scope + "/boards"
		after, err := paging.ParseText(scope, q.Cursor)
		if err != nil {
			return api.ErrInvalid
		}
		for _, board := range boards {
			if board.ID.String() <= after {
				continue
			}
			if len(out.Items) == sel.Limit {
				out.NextCursor = paging.Text(scope, out.Items[sel.Limit-1].ID.String())
				break
			}
			out.Items = append(out.Items, board)
		}
		return nil
	})
	return out, err
}

func (s Personal) Tags(ctx context.Context, a identity.Actor, q api.TagFilter) (api.TagPage, error) {
	out := api.TagPage{Items: []string{}}
	err := s.DB.Within(ctx, func(tx context.Context) error {
		sel, _, err := s.selection(tx, a, api.PersonalFilter{PageQuery: q.PageQuery, BoardID: q.BoardID}, identity.PersonalDiscover)
		if err != nil {
			return err
		}
		scope := sel.Scope + "/tags"
		after, err := paging.ParseText(scope, q.Cursor)
		if err != nil {
			return api.ErrInvalid
		}
		tags, err := s.Store.TagChoices(tx, sel.Boards, after, sel.Limit+1)
		if err != nil {
			return err
		}
		for i, tag := range tags {
			if i == sel.Limit {
				out.NextCursor = paging.Text(scope, tags[i-1].Norm)
				break
			}
			out.Items = append(out.Items, tag.Display)
		}
		return nil
	})
	return out, err
}
