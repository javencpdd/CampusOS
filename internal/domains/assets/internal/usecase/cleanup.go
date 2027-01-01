package usecase

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
)

// Sweep claims one due record. Freeze trash in a separate transaction before
// unlinking bytes: even if the second commit fails it can never be restored.
func (s Service) Sweep(ctx context.Context) (bool, error) {
	if s.Files == nil {
		return false, nil
	}
	var next domain.Object
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		o, err := s.Store.Due(ctx)
		if err != nil {
			return err
		}
		switch o.State {
		case domain.Reserved, domain.Writing:
			if err = s.release(ctx, o, audit.Actor{Kind: "system"}); err != nil {
				return err
			}
		case domain.Trash:
			linked, err := s.Store.Linked(ctx, o.ID)
			if err != nil {
				return err
			}
			if linked {
				return s.Store.Postpone(ctx, o.ID)
			}
			if _, err = s.Store.Move(ctx, o, domain.Purging, o.Digest); err != nil {
				return err
			}
		case domain.Purging, domain.Cancelled:
		default:
			return api.ErrConflict
		}
		next = o
		return nil
	})
	if errors.Is(err, api.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if next.ID != uuid.Nil {
		if err = s.erase(ctx, next.Owner, next.ID); err != nil {
			// Isolate one damaged object so other due work can still advance.
			if wait := s.Store.Postpone(ctx, next.ID); wait != nil {
				return false, errors.Join(err, wait)
			}
			return true, err
		}
	}
	return true, nil
}

func (s Service) erase(ctx context.Context, owner, id uuid.UUID) error {
	return s.DB.Within(ctx, func(ctx context.Context) error {
		o, err := s.Store.Owned(ctx, owner, id, true)
		if err != nil {
			return err
		}
		if o.State == domain.Gone {
			return nil
		}
		if o.State != domain.Purging && o.State != domain.Cancelled {
			return api.ErrConflict
		}
		linked, err := s.Store.Linked(ctx, id)
		if err != nil {
			return err
		}
		if linked {
			return api.ErrConflict
		}
		if err = s.Files.Remove(id); err != nil {
			return err
		}
		v, err := s.Store.Move(ctx, o, domain.Gone, o.Digest)
		if err != nil {
			return err
		}
		if o.State == domain.Cancelled {
			return nil
		}
		if err = s.Store.Adjust(ctx, owner, 0, -o.Size); err != nil {
			return err
		}
		return s.record(ctx, audit.Actor{Kind: "system"}, contract.AssetsObjectPurged, v)
	})
}

func (s Service) Run(ctx context.Context) {
	if s.Files == nil {
		return
	}
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		more, err := s.Sweep(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			slog.WarnContext(ctx, "asset cleanup delayed")
		}
		if more {
			timer.Reset(0)
		} else {
			timer.Reset(time.Minute)
		}
	}
}
