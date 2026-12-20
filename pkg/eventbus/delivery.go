package eventbus

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	ErrClosed        = errors.New("eventbus.closed")
	ErrOverloaded    = errors.New("eventbus.overloaded")
	ErrDrainDeadline = errors.New("eventbus.drain_deadline")
)

// delivery tracks in-flight compatibility notifications. Once closing starts,
// no additional handler may begin. Durable work belongs to the Outbox worker.
type delivery struct {
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	stopped bool
	active  int
	drained chan struct{}
}

func newDelivery() *delivery {
	ctx, cancel := context.WithCancel(context.Background())
	return &delivery{ctx: ctx, cancel: cancel, drained: make(chan struct{})}
}

func (d *delivery) start() (context.Context, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stopped {
		return nil, ErrClosed
	}
	if d.active >= 256 {
		return nil, ErrOverloaded
	}
	d.active++
	return d.ctx, nil
}

func (d *delivery) finish() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.active--
	if d.stopped && d.active == 0 {
		close(d.drained)
	}
}

func (d *delivery) stop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stopped {
		return
	}
	d.stopped = true
	d.cancel()
	if d.active == 0 {
		close(d.drained)
	}
}

func (d *delivery) wait(ctx context.Context) error {
	select {
	case <-d.drained:
		return nil
	default:
	}
	select {
	case <-d.drained:
		return nil
	case <-ctx.Done():
		return ErrDrainDeadline
	}
}

func closeWithin(shutdown func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return shutdown(ctx)
}
