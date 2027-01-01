package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
)

func (s Service) Overview(ctx context.Context, a identity.Actor) (api.Overview, error) {
	if err := s.Sessions.RequireOwner(ctx, a); err != nil {
		return api.Overview{}, err
	}
	v, err := s.Store.Overview(ctx)
	if err != nil {
		return api.Overview{}, err
	}
	v.Enabled = s.Files != nil
	v.Available = v.Enabled && s.Files.Check() == nil
	return v, nil
}

// Inspect runs explicitly from the local CLI, ideally on a quiescent
// instance. Work in bounded batches, with no open transaction during I/O.
// Never delete or re-associate a file based on this report.
func (s Service) Inspect(ctx context.Context, record bool, sources api.Sources) (api.Inspection, error) {
	if s.Files == nil || s.Files.Check() != nil {
		return api.Inspection{}, api.ErrUnavailable
	}
	report, err := s.Differences(ctx, sources)
	if err != nil {
		return api.Inspection{}, err
	}
	var cursor uuid.UUID
	for {
		batch, err := s.Store.Originals(ctx, cursor)
		if err != nil {
			return api.Inspection{}, err
		}
		if len(batch) == 0 {
			break
		}
		for _, o := range batch {
			absent, broken, err := s.Files.Integrity(ctx, o)
			if err != nil {
				return api.Inspection{}, err
			}
			if absent {
				report.Missing++
			}
			if broken {
				report.Corrupt++
			}
			report.Examined++
			cursor = o.ID
		}
	}
	err = s.Files.Walk(ctx, func(batch []domain.Stored) error {
		ids := make([]uuid.UUID, 0, len(batch))
		for _, item := range batch {
			if item.ID != uuid.Nil {
				ids = append(ids, item.ID)
			}
		}
		states, err := s.Store.States(ctx, ids)
		if err != nil {
			return err
		}
		for _, item := range batch {
			if item.ID == uuid.Nil || !item.Expected(states[item.ID]) {
				report.Untracked++
			}
		}
		return nil
	})
	if err != nil {
		return api.Inspection{}, err
	}
	if record {
		err = s.DB.Within(ctx, func(ctx context.Context) error {
			id, err := s.Store.Save(ctx, &report)
			if err != nil {
				return err
			}
			return audit.Record(ctx, s.DB.SQL(ctx), audit.Actor{Kind: "system"}, "assets.inspect", id, 1)
		})
	}
	return report, err
}
