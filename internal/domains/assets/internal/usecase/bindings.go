package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

// Bind and Unbind must be called inside the source owner's transaction.
// The source validates its own change before asking for a physical hold.
func (s Service) Bind(ctx context.Context, a identity.Actor, b api.Binding, revision int64) (api.Metadata, error) {
	if !s.DB.InTransaction(ctx) || b.ID == uuid.Nil || b.Source == "" || revision < 1 {
		return api.Metadata{}, api.ErrInvalid
	}
	if err := s.current(ctx, a); err != nil {
		return api.Metadata{}, err
	}
	return s.bind(ctx, a, b, revision)
}
func (s Service) bind(ctx context.Context, a identity.Actor, b api.Binding, revision int64) (api.Metadata, error) {
	o, err := s.Store.Owned(ctx, a.ID, b.ObjectID, true)
	if err != nil {
		return api.Metadata{}, err
	}
	if s.Files == nil || !o.CanRead(false) {
		return api.Metadata{}, api.ErrNotFound
	}
	if o.Revision != revision {
		return api.Metadata{}, api.ErrConflict
	}
	file, err := s.Files.Read(ctx, o)
	if err != nil {
		return api.Metadata{}, err
	}
	file.File.Close()
	if err = s.Store.Add(ctx, b); err != nil {
		return api.Metadata{}, err
	}
	return o.Metadata, nil
}

func (s Service) Unbind(ctx context.Context, b api.Binding) error {
	if !s.DB.InTransaction(ctx) {
		return api.ErrInvalid
	}
	return s.Store.Drop(ctx, b)
}

// No direct HTTP endpoint accepts a binding. The source passes it only
// after checking current actor, publication status and reference version.
func (s Service) OpenBound(ctx context.Context, b api.Binding) (api.Opened, error) {
	if s.Files == nil {
		return api.Opened{}, api.ErrUnavailable
	}
	o, err := s.Store.Bound(ctx, b)
	if err != nil {
		return api.Opened{}, err
	}
	if !o.CanRead(true) {
		return api.Opened{}, api.ErrNotFound
	}
	return s.Files.Read(ctx, o)
}
