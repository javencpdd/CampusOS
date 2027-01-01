package outbound

import (
	"context"
	"time"
)

// Watch maintains a bounded, cancellable operation after the caller's
// initial approval. A failed permission or lease check cancels the request
// with the supplied cause. The caller must stop the monitor before returning.
func Watch(parent context.Context, revoked error, check func(context.Context) error) (context.Context, func()) {
	ctx, cancel := context.WithCancelCause(parent)
	done := make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(350 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				probe, finish := context.WithTimeout(ctx, time.Second)
				err := check(probe)
				finish()
				if err != nil {
					cancel(revoked)
					return
				}
			}
		}
	}()
	return ctx, func() { cancel(nil); <-done }
}
