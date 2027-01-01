package usecase

import (
	"context"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/documents/api"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

func (s Service) Select(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Select) (api.Reference, error) {
	return s.change(ctx, a, id, mutation{Change: in.Change, operation: "select", event: contract.DocumentsVersionSelected, input: in, apply: func(ctx context.Context, h *domain.Head) error {
		if err := h.CheckPast(in.Version); err != nil {
			return err
		}
		v, err := s.Store.File(ctx, id, in.Version)
		if err != nil {
			return err
		}
		// Verify the retained bytes before moving the pointer. The user may
		// have already placed this original in the separate asset recycle bin.
		opened, err := s.Library.OpenBound(ctx, v.Binding())
		if err != nil {
			return err
		}
		if err = opened.File.Close(); err != nil {
			return err
		}
		h.Current = in.Version
		return nil
	}})
}

func (s Service) Remove(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Select) (api.Reference, error) {
	return s.change(ctx, a, id, mutation{Change: in.Change, operation: "remove", event: contract.DocumentsVersionRemoved, input: in, apply: func(ctx context.Context, h *domain.Head) error {
		if err := h.CheckPast(in.Version); err != nil {
			return err
		}
		v, err := s.Store.File(ctx, id, in.Version)
		if err != nil {
			return err
		}
		if err := s.Library.Unbind(ctx, v.Binding()); err != nil {
			return err
		}
		return s.Store.Remove(ctx, id, in.Version)
	}})
}

func (s Service) Trash(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Trash) (api.Reference, error) {
	event := contract.DocumentsItemTrashed
	if !in.Trashed {
		event = contract.DocumentsItemRestored
	}
	return s.change(ctx, a, id, mutation{Change: in.Change, operation: "trash", event: event, input: in, inTrash: !in.Trashed, apply: func(_ context.Context, h *domain.Head) error {
		h.Trashed = in.Trashed
		return nil
	}})
}

func (s Service) Purge(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Change) (api.Reference, error) {
	return s.change(ctx, a, id, mutation{Change: in, operation: "purge", event: contract.DocumentsItemPurged, input: in, inTrash: true, purge: true, apply: func(ctx context.Context, h *domain.Head) error {
		var before int64
		for {
			batch, err := s.Store.Versions(ctx, id, before)
			if err != nil {
				return err
			}
			if len(batch) == 0 {
				break
			}
			for _, v := range batch {
				if err := s.Library.Unbind(ctx, v.Binding()); err != nil {
					return err
				}
				before = v.Number
			}
		}
		return s.Store.Delete(ctx, h.ID)
	}})
}
