package usecase

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/domain"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/platform/outbound"
)

func (s Service) approved(ctx context.Context, j domain.Job) (bool, error) {
	scope, err := s.Library.Publication(ctx, j.Publication.Material)
	if errors.Is(err, knowledge.ErrHidden) {
		return false, nil
	}
	if err != nil || scope != j.Scope.Collection {
		return false, err
	}
	return s.Store.Approved(ctx, j)
}

// Dispatch claims one generation in a short transaction. An expired attempt
// already crossed the send boundary. Reconcile it before any retry decision.
func (s Service) Dispatch(ctx context.Context) error {
	if s.DB.InTransaction(ctx) {
		return api.ErrInvalid
	}
	var j domain.Job
	var target api.Endpoint
	send := false
	err := s.DB.Within(ctx, func(tx context.Context) error {
		var err error
		j, err = s.Store.Next(tx)
		if err != nil {
			return err
		}
		if j.State == "sending" {
			return s.Store.Finish(tx, j, domain.Finish(j, 0, "expired"))
		}
		var ok bool
		target, ok = domain.Endpoint(j.Scope, s.Sender.Endpoints())
		if !ok || j.Idempotent != target.Idempotent {
			return s.Store.Skip(tx, j)
		}
		approved, err := s.approved(tx, j)
		if err != nil {
			return err
		}
		if !approved {
			return s.Store.Skip(tx, j)
		}
		if err := s.Store.Begin(tx, j); err != nil {
			return err
		}
		j.Generation++
		send = true
		return nil
	})
	if err != nil || !send {
		return err
	}

	out := s.exchange(ctx, j, target)
	clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	return s.DB.Within(clean, func(tx context.Context) error { return s.Store.Finish(tx, j, out) })
}

func (s Service) exchange(parent context.Context, j domain.Job, target api.Endpoint) domain.Outcome {
	ctx, cancel := context.WithTimeout(parent, 6*time.Second)
	defer cancel()
	ctx, stop := outbound.Watch(ctx, events.ErrStale, func(probe context.Context) error {
		return s.DB.Within(probe, func(tx context.Context) error {
			owned, err := s.Store.Held(tx, j)
			if err != nil {
				return err
			}
			if !owned {
				return events.ErrStale
			}
			valid, err := s.approved(tx, j)
			if err != nil {
				return err
			}
			if !valid {
				return events.ErrStale
			}
			return nil
		})
	})
	status, err := s.Sender.Deliver(ctx, target, j.Publication)
	stop()
	if err == nil {
		return domain.Finish(j, status, "")
	}
	if errors.Is(context.Cause(ctx), events.ErrStale) || parent.Err() != nil {
		return domain.Finish(j, 0, "interrupted")
	}
	return domain.Finish(j, 0, "unconfirmed")
}

func (s Service) Run(ctx context.Context)     { run(ctx, "webhook", s.Dispatch) }
func (s Service) RunMail(ctx context.Context) { run(ctx, "mail", s.DispatchMail) }
func run(ctx context.Context, kind string, dispatch func(context.Context) error) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		err := dispatch(ctx)
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			timer.Reset(0)
			continue
		}
		if !errors.Is(err, events.ErrEmpty) && !errors.Is(err, events.ErrStale) {
			slog.WarnContext(ctx, "connector dispatch delayed", "kind", kind)
		}
		timer.Reset(time.Second)
	}
}
