package usecase

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"strconv"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/documents/api"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func permitted(a identity.Actor, h domain.Head) bool {
	if a.Personal == nil || h.Trashed || h.ID == uuid.Nil {
		return false
	}
	r := a.Personal.Resources
	return r.Documents.Allows(h.ID) || (r.CreateDocuments && h.Creator != uuid.Nil && h.Creator == a.Personal.GrantRef)
}

// Called by the asset reservation and seal transactions through a narrow
// port. Authorization never depends on an unverified client document ID.
func (s Service) CheckPersonalTarget(ctx context.Context, a identity.Actor, id uuid.UUID) error {
	if !s.DB.InTransaction(ctx) || id == uuid.Nil {
		return assets.ErrInvalid
	}
	if err := s.Users.CheckPersonal(ctx, a, identity.FilesWrite); err != nil {
		return err
	}
	h, err := s.Store.Lock(ctx, a.ID, id, false)
	if errors.Is(err, api.ErrHidden) || err == nil && !permitted(a, h) {
		return assets.ErrNotFound
	}
	return err
}

func (s Service) PersonalList(ctx context.Context, a identity.Actor, q assets.PersonalQuery) (api.Page, error) {
	var page api.Page
	err := s.DB.Within(ctx, func(tx context.Context) error {
		if err := s.Users.CheckPersonal(tx, a, identity.FilesList); err != nil {
			return err
		}
		limit, err := paging.Limit(q.Limit)
		if err != nil {
			return api.ErrInvalid
		}
		scope := "documents/" + a.ID.String() + "/" + a.Personal.GrantRef.String() + "/" + strconv.Itoa(limit)
		pos, err := paging.Parse(scope, q.Cursor)
		if err != nil {
			return api.ErrInvalid
		}
		items, err := s.Store.PersonalPage(tx, a, uuid.Nil, pos, limit+1)
		if err != nil {
			return err
		}
		if len(items) > limit {
			items = items[:limit]
			last := items[limit-1]
			page.NextCursor = paging.Format(scope, last.CreatedAt, last.ID)
		}
		page.Items = items
		return nil
	})
	return page, err
}
func (s Service) PersonalItem(ctx context.Context, a identity.Actor, id uuid.UUID) (api.Summary, error) {
	var result api.Summary
	err := s.DB.Within(ctx, func(tx context.Context) error {
		if id == uuid.Nil {
			return api.ErrHidden
		}
		if err := s.Users.CheckPersonal(tx, a, identity.FilesList); err != nil {
			return err
		}
		list, err := s.Store.PersonalPage(tx, a, id, paging.Position{}, 1)
		if err != nil {
			return err
		}
		if len(list) != 1 {
			return api.ErrHidden
		}
		result = list[0]
		return nil
	})
	return result, err
}
func (s Service) PersonalOpen(ctx context.Context, a identity.Actor, ref api.Reference) (assets.Opened, error) {
	var file assets.Opened
	var current int64
	check := func(tx context.Context) error {
		h, err := s.Store.Lock(tx, a.ID, ref.ID, false)
		if err != nil {
			return err
		}
		if !permitted(a, h) {
			return api.ErrHidden
		}
		if h.Revision != ref.Revision || current != 0 && current != h.Current {
			return api.ErrConflict
		}
		current = h.Current
		return nil
	}
	err := s.DB.Within(ctx, func(tx context.Context) error {
		if err := s.Users.CheckPersonal(tx, a, identity.FilesDownload); err != nil {
			return err
		}
		if err := check(tx); err != nil {
			return err
		}
		v, err := s.Store.File(tx, ref.ID, current)
		if err != nil {
			return err
		}
		file, err = s.Library.OpenBound(tx, v.Binding())
		return err
	})
	if err != nil {
		if file.File != nil {
			file.File.Close()
		}
		return assets.Opened{}, translate(err)
	}
	file.File, err = s.Users.ProtectDownload(ctx, a, file.Size, file.File, check)
	return file, translate(err)
}
