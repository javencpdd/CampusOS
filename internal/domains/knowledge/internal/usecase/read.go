package usecase

import (
	"context"
	"strconv"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s Service) Management(ctx context.Context, a identity.Actor) (api.Management, error) {
	var out api.Management
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		items, err := s.Store.Collections(ctx)
		if err != nil {
			return err
		}
		var ids []uuid.UUID
		for _, c := range items {
			for _, m := range c.Members {
				ids = append(ids, m.ID)
			}
		}
		names, err := s.Accounts.DisplayNames(ctx, ids)
		if err != nil {
			return err
		}
		for _, c := range items {
			for i, m := range c.Members {
				c.Members[i].Name = names[m.ID]
			}
		}
		out.Collections = items
		return nil
	})
	if err != nil {
		return api.Management{}, err
	}
	return out, nil
}

func (s Service) Directory(ctx context.Context, a identity.Actor) (api.Directory, error) {
	var out api.Directory
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.reader(ctx, a); err != nil {
			return err
		}
		items, err := s.Store.Directory(ctx, a.ID)
		out.Collections = items
		return err
	})
	if err != nil {
		return api.Directory{}, err
	}
	return out, nil
}

func (s Service) Records(ctx context.Context, a identity.Actor, id uuid.UUID, q api.PageQuery, manage bool) (api.Records, error) {
	var out api.Records
	scope := "materials/" + id.String() + "/" + a.ID.String() + "/" + strconv.FormatBool(manage)
	pos, err := paging.Parse(scope, q.Cursor)
	if err != nil {
		return out, api.ErrInvalid
	}
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if manage {
			if err := s.Accounts.RequireOwner(ctx, a); err != nil {
				return err
			}
		} else if err := s.reader(ctx, a); err != nil {
			return err
		}
		if _, err := s.Store.Collection(ctx, a.ID, id, manage); err != nil {
			return err
		}
		items, err := s.Store.List(ctx, id, manage, pos)
		if err != nil {
			return err
		}
		if len(items) > paging.Size {
			items = items[:paging.Size]
			last := items[len(items)-1]
			out.NextCursor = paging.Format(scope, last.Time, last.ID)
		}
		out.Items = items
		return nil
	})
	if err != nil {
		return api.Records{}, err
	}
	return out, nil
}

func (s Service) List(ctx context.Context, a identity.Actor, id uuid.UUID, q api.PageQuery) (api.Page, error) {
	records, err := s.Records(ctx, a, id, q, false)
	if err != nil {
		return api.Page{}, err
	}
	out := api.Page{Items: make([]api.Overview, len(records.Items)), NextCursor: records.NextCursor}
	for i, r := range records.Items {
		out.Items[i] = r.Overview
	}
	return out, nil
}

func (s Service) History(ctx context.Context, a identity.Actor, id uuid.UUID, q api.HistoryQuery) (api.History, error) {
	before := int64(1 << 53)
	if q.Before != "" {
		n, err := domain.Number(q.Before)
		if err != nil {
			return api.History{}, err
		}
		before = n
	}
	var out api.History
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		items, err := s.Store.History(ctx, id, before)
		if err != nil {
			return err
		}
		if len(items) > paging.Size {
			items = items[:paging.Size]
			out.NextBefore = strconv.FormatInt(items[len(items)-1].Revision, 10)
		}
		out.Items = items
		return nil
	})
	if err != nil {
		return api.History{}, err
	}
	return out, nil
}

func (s Service) Revision(ctx context.Context, a identity.Actor, id uuid.UUID, q api.RevisionQuery) (api.Revision, error) {
	n, err := domain.Number(q.Revision)
	if err != nil {
		return api.Revision{}, err
	}
	var out api.Revision
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		v, err := s.Store.Revision(ctx, api.Reference{ID: id, Revision: n})
		out = v
		return err
	})
	if err != nil {
		return api.Revision{}, err
	}
	return out, nil
}

func (s Service) Edition(ctx context.Context, a identity.Actor, id uuid.UUID, q api.RevisionQuery) (api.Edition, error) {
	n, err := domain.Number(q.Revision)
	if err != nil {
		return api.Edition{}, err
	}
	var out api.Edition
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.reader(ctx, a); err != nil {
			return err
		}
		v, err := s.Store.Edition(ctx, a.ID, api.Reference{ID: id, Revision: n})
		out = v
		return err
	})
	if err != nil {
		return api.Edition{}, err
	}
	return out, nil
}
