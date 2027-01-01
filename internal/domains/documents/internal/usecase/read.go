package usecase

import (
	"context"
	"strconv"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/documents/api"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s Service) List(ctx context.Context, a identity.Actor, q api.Query) (api.Page, error) {
	if q.View != "" && q.View != "trash" {
		return api.Page{}, api.ErrInvalid
	}
	scope := "documents/" + a.ID.String() + "/" + q.View
	p, err := paging.Parse(scope, q.Cursor)
	if err != nil {
		return api.Page{}, api.ErrInvalid
	}
	var page api.Page
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.current(ctx, a); err != nil {
			return err
		}
		items, err := s.Store.Page(ctx, a.ID, q.View == "trash", p)
		if err != nil {
			return err
		}
		if len(items) > paging.Size {
			items = items[:paging.Size]
			last := items[len(items)-1]
			page.NextCursor = paging.Format(scope, last.CreatedAt, last.ID)
		}
		page.Items = items
		return nil
	})
	if err != nil {
		return api.Page{}, err
	}
	return page, nil
}

// Hold read locks on the session and current document until the selected
// binding has been checked. Every downstream consumer re-enters this path.
func (s Service) check(ctx context.Context, a identity.Actor, ref api.Reference) (domain.Head, error) {
	if err := s.current(ctx, a); err != nil {
		return domain.Head{}, err
	}
	h, err := s.Store.Lock(ctx, a.ID, ref.ID, false)
	if err != nil {
		return domain.Head{}, err
	}
	if h.Trashed || h.Revision != ref.Revision {
		return domain.Head{}, api.ErrHidden
	}
	return h, nil
}
func (s Service) History(ctx context.Context, a identity.Actor, id uuid.UUID, q api.HistoryQuery) (api.History, error) {
	rev, err := domain.Positive(q.Revision)
	if err != nil {
		return api.History{}, err
	}
	var before int64
	if q.Before != "" {
		before, err = domain.Positive(q.Before)
		if err != nil {
			return api.History{}, err
		}
	}
	var result api.History
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if _, err := s.check(ctx, a, api.Reference{ID: id, Revision: rev}); err != nil {
			return err
		}
		versions, err := s.Store.Versions(ctx, id, before)
		if err != nil {
			return err
		}
		if len(versions) > paging.Size {
			versions = versions[:paging.Size]
			result.NextBefore = strconv.FormatInt(versions[len(versions)-1].Number, 10)
		}
		result.Items = make([]api.File, len(versions))
		for i, v := range versions {
			result.Items[i] = v.File
		}
		return nil
	})
	if err != nil {
		return api.History{}, err
	}
	return result, nil
}

func (s Service) Open(ctx context.Context, a identity.Actor, ref api.Reference, number int64) (assets.Opened, error) {
	var out assets.Opened
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		h, err := s.check(ctx, a, ref)
		if err != nil {
			return err
		}
		if number == 0 {
			number = h.Current
		}
		v, err := s.Store.File(ctx, h.ID, number)
		if err != nil {
			return err
		}
		out, err = s.Library.OpenBound(ctx, v.Binding())
		return err
	})
	if err != nil {
		if out.File != nil {
			out.File.Close()
		}
		return assets.Opened{}, translate(err)
	}
	return out, nil
}
