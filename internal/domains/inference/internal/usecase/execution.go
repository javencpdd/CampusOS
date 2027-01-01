package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/outbound"
)

// A successful claim is the dispatch boundary. Only its winner may send.
// The monitor uses independent, short transactions on the same instance.
func (e *execution) run(ctx context.Context) (api.Result, error) {
	if e.s.DB.InTransaction(ctx) {
		return api.Result{}, api.ErrInvalid
	}
	if err := e.claim(ctx); err != nil {
		// An unsuccessful second claim must never cancel a sending run.
		clean, cancel := cleanup(ctx)
		defer cancel()
		_ = e.s.DB.Within(clean, func(tx context.Context) error {
			return e.s.finish(tx, e.id, domain.End{State: "cancelled", Reason: "access"})
		})
		return api.Result{}, err
	}
	text, err := e.exchange(ctx)
	return e.complete(ctx, text, err)
}

func (e *execution) exchange(parent context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(parent, time.Duration(e.p.TimeoutSeconds)*time.Second)
	defer cancel()
	ctx, stop := outbound.Watch(ctx, api.ErrStopped, func(probe context.Context) error {
		return e.s.DB.Within(probe, func(tx context.Context) error { return e.authorize(tx) })
	})
	text, err := e.s.Provider.Send(ctx, e.id, e.target, e.data)
	stop()
	cause := context.Cause(ctx)
	if errors.Is(cause, api.ErrStopped) || errors.Is(cause, context.DeadlineExceeded) || parent.Err() != nil {
		return "", cause
	}
	return text, err
}

func outcome(sendErr error) domain.End {
	switch {
	case sendErr == nil:
		return domain.End{State: "completed"}
	case errors.Is(sendErr, api.ErrProvider):
		return domain.End{State: "failed", Reason: "provider"}
	case errors.Is(sendErr, api.ErrStopped):
		return domain.End{State: "unknown", Reason: "access"}
	case errors.Is(sendErr, context.DeadlineExceeded):
		return domain.End{State: "unknown", Reason: "timeout"}
	case errors.Is(sendErr, context.Canceled):
		return domain.End{State: "unknown", Reason: "stopped"}
	default:
		return domain.End{State: "unknown", Reason: "interrupted"}
	}
}

// The result is exposed only after a fresh check and terminal compare-and-set
// commit together. A lost client can never leave a result available to replay.
func (e *execution) complete(ctx context.Context, text string, sendErr error) (api.Result, error) {
	clean, cancel := cleanup(ctx)
	defer cancel()
	end := outcome(sendErr)
	err := e.s.DB.Within(clean, func(tx context.Context) error {
		if sendErr == nil {
			err := e.s.DB.Within(tx, func(scope context.Context) error { return e.authorize(scope) })
			switch {
			case err != nil:
				end = domain.End{State: "discarded", Reason: "access"}
			case ctx.Err() != nil:
				end = domain.End{State: "discarded", Reason: "stopped"}
			default:
				end.Size = len(text)
			}
		}
		return e.s.finish(tx, e.id, end)
	})
	if err != nil {
		return api.Result{}, api.ErrUnknown
	}
	if end.State == "completed" && ctx.Err() == nil {
		return api.Result{ID: e.id, State: "completed", Text: text}, nil
	}
	if end.State == "discarded" || ctx.Err() != nil || errors.Is(sendErr, api.ErrStopped) {
		return api.Result{}, api.ErrStopped
	}
	if end.State == "failed" {
		return api.Result{}, api.ErrProvider
	}
	return api.Result{}, api.ErrUnknown
}
