package usecase

import (
	"context"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type Lists interface {
	Queue(context.Context, identity.Actor, uuid.UUID, bool, paging.Position) ([]api.Item, error)
	Personal(context.Context, uuid.UUID, bool, paging.Position) ([]api.Personal, error)
}

func Queue(ctx context.Context, store Lists, a identity.Actor, board uuid.UUID, q api.Selection) (api.Page, error) {
	if q.View != "" && q.View != "pending" && q.View != "history" {
		return api.Page{}, api.ErrInvalid
	}
	scope := a.ID.String() + "/review/" + board.String() + "/" + q.View
	p, err := paging.Parse(scope, q.Cursor)
	if err != nil {
		return api.Page{}, api.ErrInvalid
	}
	rows, err := store.Queue(ctx, a, board, q.View == "history", p)
	if err != nil {
		return api.Page{}, err
	}
	out := api.Page{Items: rows}
	if len(rows) > paging.Size {
		out.Items = rows[:paging.Size]
		last := out.Items[paging.Size-1]
		out.NextCursor = paging.Format(scope, last.CreatedAt, last.ID)
	}
	return out, nil
}

func Personal(ctx context.Context, store Lists, a identity.Actor, q api.Selection) (api.PersonalPage, error) {
	if !a.Is(identity.User) {
		return api.PersonalPage{}, identity.ErrForbidden
	}
	if q.BoardID != "" || (q.View != "" && q.View != "reports" && q.View != "actions") {
		return api.PersonalPage{}, api.ErrInvalid
	}
	scope := a.ID.String() + "/personal/" + q.View
	p, err := paging.Parse(scope, q.Cursor)
	if err != nil {
		return api.PersonalPage{}, api.ErrInvalid
	}
	rows, err := store.Personal(ctx, a.ID, q.View != "actions", p)
	if err != nil {
		return api.PersonalPage{}, err
	}
	out := api.PersonalPage{Items: rows}
	if len(rows) > paging.Size {
		out.Items = rows[:paging.Size]
		last := out.Items[paging.Size-1]
		out.NextCursor = paging.Format(scope, last.CreatedAt, last.ID)
	}
	return out, nil
}
