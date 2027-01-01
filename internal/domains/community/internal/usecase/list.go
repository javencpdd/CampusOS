package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type Lists interface {
	EnabledBoards(context.Context) ([]api.Board, error)
	ListThreads(context.Context, uuid.UUID, domain.Selection) ([]domain.ListRow, error)
}

func Boards(ctx context.Context, sessions Sessions, store Lists, actor identity.Actor) (api.BoardList, error) {
	if err := RequireUser(ctx, sessions, actor); err != nil {
		return api.BoardList{}, err
	}
	boards, err := store.EnabledBoards(ctx)
	if err != nil {
		return api.BoardList{}, err
	}
	if boards == nil {
		boards = []api.Board{}
	}
	return api.BoardList{Items: boards}, nil
}

func List(ctx context.Context, sessions Sessions, store Lists, actor identity.Actor, q api.ThreadQuery) (api.ThreadPage, error) {
	if err := RequireUser(ctx, sessions, actor); err != nil {
		return api.ThreadPage{}, err
	}
	raw := q.Cursor
	if q.Tag != "" {
		q.Cursor = ""
	}
	selection, err := domain.Select(q)
	if err != nil {
		return api.ThreadPage{}, err
	}
	tagScope := actor.ID.String() + "/" + selection.TagScope()
	if selection.Tag != "" {
		pos, err := paging.Parse(tagScope, raw)
		if err != nil {
			return api.ThreadPage{}, api.ErrInvalid
		}
		selection.Before, selection.BeforeID = pos.Time, pos.ID
	}
	rows, err := store.ListThreads(ctx, actor.ID, selection)
	if err != nil {
		return api.ThreadPage{}, err
	}
	out := api.ThreadPage{Items: make([]api.ThreadSummary, 0, domain.PageSize)}
	for _, row := range rows {
		if !selection.Allows(actor, row) {
			return api.ThreadPage{}, api.ErrNotFound
		}
		if len(out.Items) == domain.PageSize {
			last := out.Items[domain.PageSize-1]
			if selection.Tag != "" {
				out.NextCursor = paging.Format(tagScope, last.CreatedAt, last.ID)
			} else {
				out.NextCursor = selection.Cursor(last)
			}
			break
		}
		item := row.Summary
		item.Visibility = row.Visibility
		item.Mine = row.AuthorID == actor.ID
		out.Items = append(out.Items, item)
	}
	return out, nil
}
