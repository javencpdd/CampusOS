package events

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/campusos/CampusOS/internal/platform/db"
)

type Worker struct {
	Database *db.Database
	Consumer string
	Handle   Handler
}

func (w Worker) Once(ctx context.Context) error {
	lease, err := Claim(ctx, w.Database, w.Consumer)
	if err != nil {
		return err
	}
	bounded, cancel := context.WithTimeout(ctx, LeaseTime*2/3)
	err = Complete(bounded, w.Database, lease, w.Handle)
	cancel()
	if err == nil || errors.Is(err, ErrStale) || ctx.Err() != nil {
		return err
	}
	if fail := Fail(ctx, w.Database, lease, err); fail != nil {
		return fail
	}
	return err
}

// Run drains a backlog without sleeping between items. An empty queue
// uses a single indexed poll per second. Never log consumer inputs or
// arbitrary errors that might contain personal or provider data.
func (w Worker) Run(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		err := w.Once(ctx)
		if ctx.Err() != nil {
			return
		}
		delay := time.Duration(0)
		switch {
		case errors.Is(err, ErrEmpty):
			delay = time.Second
		case errors.Is(err, ErrDead):
			slog.WarnContext(ctx, "delivery suspended", "consumer", w.Consumer)
		case errors.Is(err, ErrStale):
			delay = 100 * time.Millisecond
		case err != nil:
			slog.WarnContext(ctx, "delivery delayed", "consumer", w.Consumer)
			delay = time.Second
		}
		timer.Reset(delay)
	}
}
