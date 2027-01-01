package usecase

import (
	"context"
	"github.com/google/uuid"
	"strconv"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s Service) PersonalFiles(ctx context.Context, a identity.Actor, q api.PersonalQuery) (api.FilePage, error) {
	var page api.FilePage
	err := s.DB.Within(ctx, func(tx context.Context) error {
		if err := s.Sessions.CheckPersonal(tx, a, identity.FilesList); err != nil {
			return err
		}
		if s.Files == nil || s.Files.Check() != nil {
			return api.ErrUnavailable
		}
		limit, err := paging.Limit(q.Limit)
		if err != nil {
			return api.ErrInvalid
		}
		scope := "files/" + a.ID.String() + "/" + a.Personal.GrantRef.String() + "/" + strconv.Itoa(limit)
		pos, err := paging.Parse(scope, q.Cursor)
		if err != nil {
			return api.ErrInvalid
		}
		items, err := s.Store.PersonalFiles(tx, a, uuid.Nil, pos, limit+1)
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
func (s Service) personalFile(tx context.Context, a identity.Actor, id uuid.UUID) (api.PersonalFile, error) {
	if id == uuid.Nil {
		return api.PersonalFile{}, api.ErrNotFound
	}
	list, err := s.Store.PersonalFiles(tx, a, id, paging.Position{}, 1)
	if err != nil {
		return api.PersonalFile{}, err
	}
	if len(list) != 1 {
		return api.PersonalFile{}, api.ErrNotFound
	}
	return list[0], nil
}
func (s Service) PersonalFile(ctx context.Context, a identity.Actor, id uuid.UUID) (api.PersonalFile, error) {
	var result api.PersonalFile
	err := s.DB.Within(ctx, func(tx context.Context) error {
		if err := s.Sessions.CheckPersonal(tx, a, identity.FilesList); err != nil {
			return err
		}
		if s.Files == nil || s.Files.Check() != nil {
			return api.ErrUnavailable
		}
		var err error
		result, err = s.personalFile(tx, a, id)
		return err
	})
	return result, err
}

func (s Service) PersonalOpen(ctx context.Context, a identity.Actor, id uuid.UUID, revision int64) (api.Opened, error) {
	check := func(tx context.Context) error {
		file, err := s.personalFile(tx, a, id)
		if err != nil {
			return err
		}
		if file.Revision != revision {
			return api.ErrConflict
		}
		return nil
	}
	var result api.Opened
	err := s.DB.Within(ctx, func(tx context.Context) error {
		if err := s.Sessions.CheckPersonal(tx, a, identity.FilesDownload); err != nil {
			return err
		}
		if s.Files == nil {
			return api.ErrUnavailable
		}
		if err := check(tx); err != nil {
			return err
		}
		obj, err := s.Store.Owned(tx, a.ID, id, false)
		if err != nil {
			return err
		}
		if !obj.CanRead(false) || obj.Revision != revision {
			return api.ErrNotFound
		}
		result, err = s.Files.Read(tx, obj)
		return err
	})
	if err != nil {
		if result.File != nil {
			result.File.Close()
		}
		return api.Opened{}, err
	}
	result.File, err = s.Sessions.ProtectDownload(ctx, a, result.Size, result.File, check)
	return result, err
}
