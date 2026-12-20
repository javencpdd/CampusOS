package reliability

import (
	"context"
	"errors"
	"testing"
	"time"

	platformmodule "github.com/campusos/CampusOS/internal/platform/module"
	"github.com/campusos/CampusOS/pkg/eventbus"
)

func TestModulePreparesOutboxBeforeStartingItsWorker(t *testing.T) {
	ctx := t.Context()
	app := platformmodule.NewAppContext()
	if err := BindMemoryAdapter(app); err != nil {
		t.Fatal(err)
	}
	bus := eventbus.NewMemoryEventBus()
	t.Cleanup(func() { _ = bus.Close() })
	if err := app.Provide("platform.event-bus", bus); err != nil {
		t.Fatal(err)
	}
	module := NewModule()
	if err := module.Register(app); err != nil {
		t.Fatal(err)
	}
	worker := module.Service().worker
	if err := module.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer module.Stop(ctx)
	worker.mu.RLock()
	started := worker.done != nil
	worker.mu.RUnlock()
	if started {
		t.Fatal("outbox began polling before dependent modules could register")
	}
}

func TestTimedOutWorkerShutdownStillFencesRestart(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	worker := NewWorker(store, WorkerConfig{PollInterval: time.Millisecond})
	available := make(chan struct{})
	release := make(chan struct{})
	worker.Register("owned.shutdown", func(context.Context, Event) error {
		close(available)
		<-release
		return nil
	})
	event, err := NewEvent("owned.shutdown", "test", "owned", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Enqueue(ctx, &event); err != nil {
		t.Fatal(err)
	}
	worker.Start(ctx)
	defer func() {
		close(release)
		_ = worker.Stop(context.Background())
	}()
	select {
	case <-available:
	case <-time.After(time.Second):
		t.Fatal("outbox did not claim the pending event")
	}
	worker.mu.RLock()
	first := worker.done
	worker.mu.RUnlock()
	short, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()
	if err := worker.Stop(short); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected bounded wait, got %v", err)
	}
	worker.Start(ctx)
	worker.mu.RLock()
	current := worker.done
	worker.mu.RUnlock()
	if current != first {
		t.Fatal("started a second Outbox worker during the first worker's shutdown")
	}
}
