package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/platform/observability/trace"
)

func (s Service) finish(ctx context.Context, id uuid.UUID, end domain.End) error {
	ref, err := s.Store.Finish(ctx, id, end)
	if err != nil {
		return err
	}
	tx := s.DB.SQL(ctx)
	if err := audit.Record(ctx, tx, audit.Actor{Kind: "system"}, "inference."+end.State, id, ref.Revision); err != nil {
		return err
	}
	return events.Append(ctx, tx, contract.InferenceRunFinished, id, ref.Revision, trace.Correlation(ctx))
}

func (s Service) expire(ctx context.Context) error {
	return s.sweep(ctx, false)
}
func (s Service) sweep(ctx context.Context, startup bool) error {
	rows, err := s.Store.Expired(ctx, startup)
	if err != nil {
		return err
	}
	for _, v := range rows {
		end := domain.End{State: "cancelled", Reason: "expired"}
		if startup {
			end.Reason = "interrupted"
		}
		if v.State == "sending" {
			end.State = "unknown"
		}
		if err := s.finish(ctx, v.ID, end); err != nil {
			return err
		}
	}
	return nil
}

func (s Service) Recover(ctx context.Context) error { return s.DB.Within(ctx, s.expire) }

func (s Service) Worker(ctx context.Context) {
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for ctx.Err() == nil {
		run, cancel := context.WithTimeout(ctx, 3*time.Second)
		err := s.Recover(run)
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Warn("inference recovery postponed")
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
