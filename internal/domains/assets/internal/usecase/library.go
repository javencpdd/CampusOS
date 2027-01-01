package usecase

import (
	"context"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s Service) List(ctx context.Context, a identity.Actor, q api.Query) (api.Page, error) {
	if err := s.current(ctx, a); err != nil {
		return api.Page{}, err
	}
	if q.View == "" {
		q.View = domain.Ready
	}
	if q.View != domain.Ready && q.View != domain.Trash {
		return api.Page{}, api.ErrInvalid
	}
	scope := "assets/" + a.ID.String() + "/" + q.View
	pos, err := paging.Parse(scope, q.Cursor)
	if err != nil {
		return api.Page{}, api.ErrInvalid
	}
	if s.Files == nil {
		return api.Page{Items: []api.Entry{}}, nil
	}
	if err = s.Files.Check(); err != nil {
		return api.Page{}, api.ErrUnavailable
	}
	usage, err := s.Store.Usage(ctx, a.ID, s.Capacity)
	if err != nil {
		return api.Page{}, err
	}
	items, err := s.Store.List(ctx, a.ID, q.View, pos)
	if err != nil {
		return api.Page{}, err
	}
	out := api.Page{Enabled: true, Usage: usage, Items: items}
	if len(items) > paging.Size {
		out.Items = items[:paging.Size]
		last := out.Items[paging.Size-1]
		out.NextCursor = paging.Format(scope, last.CreatedAt, last.ID)
	}
	return out, nil
}

func (s Service) Open(ctx context.Context, a identity.Actor, id uuid.UUID) (api.Opened, error) {
	if err := s.current(ctx, a); err != nil {
		return api.Opened{}, err
	}
	o, err := s.Store.Owned(ctx, a.ID, id, false)
	if err != nil {
		return api.Opened{}, err
	}
	if s.Files == nil || !o.CanRead(false) {
		return api.Opened{}, api.ErrNotFound
	}
	return s.Files.Read(ctx, o)
}

func (s Service) Reserve(ctx context.Context, a identity.Actor, in api.Reserve) (api.Version, error) {
	in, kind, err := domain.Validate(in)
	if err != nil {
		return api.Version{}, err
	}
	return s.change(ctx, a, "assets.reserve", in.CommandID, in, contract.AssetsUploadReserved, func(ctx context.Context) (api.Version, error) {
		return s.Store.Reserve(ctx, a.ID, in, kind, s.Capacity)
	})
}

func (s Service) Trash(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Trash) (api.Version, error) {
	if in.ExpectedRevision < 1 || in.CommandID == uuid.Nil {
		return api.Version{}, api.ErrInvalid
	}
	event, next := contract.AssetsObjectTrashed, domain.Trash
	if !in.Trashed {
		event, next = contract.AssetsObjectRestored, domain.Ready
	}
	input := struct {
		ID uuid.UUID
		api.Trash
	}{id, in}
	return s.change(ctx, a, "assets.trash", in.CommandID, input, event, func(ctx context.Context) (api.Version, error) {
		o, err := s.Store.Owned(ctx, a.ID, id, true)
		if err != nil {
			return api.Version{}, err
		}
		if !o.CanTrash(in) {
			return api.Version{}, api.ErrConflict
		}
		if next == domain.Ready {
			file, err := s.Files.Read(ctx, o)
			if err != nil {
				return api.Version{}, err
			}
			file.File.Close()
		}
		return s.Store.Move(ctx, o, next, o.Digest)
	})
}
