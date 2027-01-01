package usecase

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
)

// Upload holds no database connection while waiting for the client. Only
// the writer that moved this never-reused reservation to writing can seal it.
func (s Service) Upload(ctx context.Context, a identity.Actor, id uuid.UUID, size int64, in io.Reader) (api.Version, error) {
	return s.upload(ctx, a, id, size, in, func(tx context.Context) error { return s.current(tx, a) })
}
func (s Service) upload(ctx context.Context, a identity.Actor, id uuid.UUID, size int64, in io.Reader, check func(context.Context) error) (api.Version, error) {
	if s.Files == nil {
		return api.Version{}, api.ErrUnavailable
	}
	var o domain.Object
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := check(ctx); err != nil {
			return err
		}
		var err error
		o, err = s.Store.Owned(ctx, a.ID, id, true)
		if err != nil {
			return err
		}
		switch o.State {
		case domain.Ready:
			return nil
		case domain.Reserved:
			if o.Expired {
				return api.ErrConflict
			}
			_, err = s.Store.Move(ctx, o, domain.Writing, "")
			return err
		default:
			return api.ErrConflict
		}
	})
	if err != nil {
		return api.Version{}, err
	}
	if o.State == domain.Ready {
		if size != o.Size {
			return api.Version{}, api.ErrConflict
		}
		if err = s.Files.Match(ctx, o, in); err != nil {
			return api.Version{}, err
		}
		if a.Personal != nil {
			if err = s.DB.Within(ctx, check); err != nil {
				return api.Version{}, err
			}
		}
		return o.Version, nil
	}
	confirmed := false
	defer func() {
		if !confirmed {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			// If commit was ambiguous, re-read the state before touching files.
			// A failed cleanup remains eligible for the expiry worker.
			s.abortWriter(cleanup, o)
		}
	}()
	if o.Size != size {
		return api.Version{}, api.ErrInvalid
	}
	digest, err := s.Files.Stage(ctx, o, in)
	if err != nil {
		return api.Version{}, err
	}
	var result api.Version
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if err := check(ctx); err != nil {
			return err
		}
		current, err := s.Store.Owned(ctx, a.ID, id, true)
		if err != nil {
			return err
		}
		if current.State != domain.Writing || current.Expired || current.Revision != o.Revision {
			return api.ErrConflict
		}
		if err = s.Files.Seal(id); err != nil {
			return err
		}
		if err = s.Store.Adjust(ctx, a.ID, -o.Size, o.Size); err != nil {
			return err
		}
		result, err = s.Store.Move(ctx, current, domain.Ready, digest)
		if err != nil {
			return err
		}
		return s.record(ctx, audit.Actor{ID: a.ID, Kind: "user"}, contract.AssetsObjectConfirmed, result)
	})
	if err != nil {
		return api.Version{}, err
	}
	confirmed = true
	return result, nil
}

func (s Service) Cancel(ctx context.Context, a identity.Actor, id uuid.UUID) error {
	return s.cancel(ctx, a, id, func(tx context.Context) error { return s.current(tx, a) })
}
func (s Service) cancel(ctx context.Context, a identity.Actor, id uuid.UUID, check func(context.Context) error) error {
	if s.Files == nil {
		return api.ErrUnavailable
	}
	return s.DB.Within(ctx, func(ctx context.Context) error {
		if err := check(ctx); err != nil {
			return err
		}
		o, err := s.Store.Owned(ctx, a.ID, id, true)
		if err != nil {
			return err
		}
		if o.State == domain.Cancelled || o.State == domain.Gone && o.Digest == "" {
			return nil
		}
		if o.State != domain.Reserved {
			return api.ErrConflict
		}
		return s.release(ctx, o, audit.Actor{ID: a.ID, Kind: "user"})
	})
}

func (s Service) release(ctx context.Context, o domain.Object, actor audit.Actor) error {
	if o.State != domain.Reserved && o.State != domain.Writing {
		return api.ErrConflict
	}
	v, err := s.Store.Move(ctx, o, domain.Cancelled, "")
	if err != nil {
		return err
	}
	if err = s.Store.Adjust(ctx, o.Owner, -o.Size, 0); err != nil {
		return err
	}
	return s.record(ctx, actor, contract.AssetsUploadCancelled, v)
}

func (s Service) abortWriter(ctx context.Context, initial domain.Object) {
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		o, err := s.Store.Owned(ctx, initial.Owner, initial.ID, true)
		if err != nil {
			return err
		}
		if o.State != domain.Writing || o.Revision != initial.Revision {
			return api.ErrConflict
		}
		return s.release(ctx, o, audit.Actor{Kind: "system"})
	})
	if err == nil {
		_ = s.erase(ctx, initial.Owner, initial.ID)
	}
}
