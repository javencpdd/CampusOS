package eventbus

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemoryShutdownCancelsAndWaitsForActiveHandler(t *testing.T) {
	bus := NewMemoryEventBus()
	started, finished := make(chan struct{}), make(chan struct{})
	if err := bus.Subscribe("test", func(ctx context.Context, _ Event) error {
		close(started)
		<-ctx.Done()
		close(finished)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := bus.Publish(t.Context(), Event{Type: "test"}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("handler did not start")
	}
	if err := bus.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-finished:
	default:
		t.Fatal("close returned before the handler finished")
	}
	if err := bus.Publish(t.Context(), Event{Type: "test"}); !errors.Is(err, ErrClosed) {
		t.Fatal("closed bus accepted a publication", err)
	}
}

func TestMemoryShutdownDoesNotWaitForeverForHandler(t *testing.T) {
	bus := NewMemoryEventBus()
	wait := make(chan struct{})
	started := make(chan struct{})
	t.Cleanup(func() { close(wait); _ = bus.Close() })
	if err := bus.Subscribe("test", func(context.Context, Event) error {
		close(started)
		<-wait
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := bus.Publish(t.Context(), Event{Type: "test"}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("handler did not start")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if err := bus.Shutdown(ctx); !errors.Is(err, ErrDrainDeadline) {
		t.Fatal("expected drain deadline for a handler ignoring cancellation", err)
	}
}
