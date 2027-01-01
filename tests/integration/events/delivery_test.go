package events_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/tests/fixtures"
)

const inbox = "fixture.inbox"

func queue(t *testing.T) *db.Database {
	t.Helper()
	_, pool := fixtures.Instance(t)
	ctx := t.Context()
	d := db.New(pool)
	// Keep totals in this delivery-only fixture independent of domain subscriptions.
	if _, err := pool.Exec(ctx, `DELETE FROM events.routes;
 CREATE TABLE test_effects(event_id uuid PRIMARY KEY);
 INSERT INTO events.routes(consumer,event_name) VALUES ('fixture.inbox','community.thread.published')`); err != nil {
		t.Fatal(err)
	}
	if err := events.Append(ctx, d.SQL(ctx), contract.CommunityThreadPublished, uuid.New(), 1, uuid.New()); err != nil {
		t.Fatal(err)
	}
	return d
}

func claim(t *testing.T, d *db.Database) events.Lease {
	t.Helper()
	l, err := events.Claim(t.Context(), d, inbox)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func exec(t *testing.T, d *db.Database, sql string, args ...any) {
	t.Helper()
	if _, err := d.SQL(t.Context()).Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func expire(t *testing.T, d *db.Database, l events.Lease) {
	t.Helper()
	exec(t, d, "UPDATE events.deliveries SET available_at=clock_timestamp()-interval '1 second' WHERE id=$1", l.ID)
}

func count(t *testing.T, d *db.Database, want int) {
	t.Helper()
	var n int
	if err := d.SQL(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM test_effects").Scan(&n); err != nil || n != want {
		t.Fatal(n, want, err)
	}
}

func effect(d *db.Database) events.Handler {
	return func(ctx context.Context, e contract.Envelope) error {
		if e.Name != contract.CommunityThreadPublished || e.SchemaVersion != 1 || e.ResourceID == uuid.Nil || e.OccurredAt.IsZero() {
			return events.ErrUnsupported
		}
		_, err := d.SQL(ctx).Exec(ctx, "INSERT INTO test_effects(event_id) VALUES($1)", e.EventID)
		return err
	}
}

func TestOneWorkerClaimsAndCommitsOnce(t *testing.T) {
	t.Parallel()
	d := queue(t)
	ctx := t.Context()
	var group sync.WaitGroup
	var claimed atomic.Int32
	claims := make(chan events.Lease, 12)
	for range cap(claims) {
		group.Go(func() {
			l, err := events.Claim(ctx, d, inbox)
			if err == nil {
				claimed.Add(1)
				claims <- l
			} else if !errors.Is(err, events.ErrEmpty) {
				t.Error(err)
			}
		})
	}
	group.Wait()
	if claimed.Load() != 1 {
		t.Fatal(claimed.Load())
	}
	l := <-claims
	if err := events.Complete(ctx, d, l, effect(d)); err != nil {
		t.Fatal(err)
	}
	if err := events.Complete(ctx, d, l, effect(d)); !errors.Is(err, events.ErrStale) {
		t.Fatal(err)
	}
	if _, err := events.Claim(ctx, d, inbox); !errors.Is(err, events.ErrEmpty) {
		t.Fatal(err)
	}
	if err := events.Replay(ctx, d, l.ID, l.Generation); !errors.Is(err, events.ErrStale) {
		t.Fatal(err)
	}
	count(t, d, 1)
}

func TestExpiredGenerationAndRollback(t *testing.T) {
	t.Parallel()
	d := queue(t)
	ctx := t.Context()
	abandoned := claim(t, d)
	expire(t, d, abandoned)
	fresh := claim(t, d)
	if fresh.Generation != abandoned.Generation+1 || fresh.Attempts != 2 || fresh.ID != abandoned.ID {
		t.Fatal(fresh)
	}
	for _, err := range []error{events.Complete(ctx, d, abandoned, effect(d)), events.Fail(ctx, d, abandoned, errors.New("late"))} {
		if !errors.Is(err, events.ErrStale) {
			t.Fatal(err)
		}
	}
	count(t, d, 0)
	fail := errors.New("rolled back")
	err := events.Complete(ctx, d, fresh, func(ctx context.Context, e contract.Envelope) error {
		if err := effect(d)(ctx, e); err != nil {
			return err
		}
		return fail
	})
	if !errors.Is(err, fail) {
		t.Fatal(err)
	}
	count(t, d, 0)
	err = events.Complete(ctx, d, fresh, func(ctx context.Context, e contract.Envelope) error {
		if err := effect(d)(ctx, e); err != nil {
			return err
		}
		_, err := d.SQL(ctx).Exec(ctx, "UPDATE events.deliveries SET available_at=clock_timestamp()-interval '1 second' WHERE id=$1", fresh.ID)
		return err
	})
	if !errors.Is(err, events.ErrStale) {
		t.Fatal(err)
	}
	count(t, d, 0)
	exec(t, d, "ALTER TABLE events.deliveries ADD CONSTRAINT deny_receipt CHECK (state<>'done')")
	if err = events.Complete(ctx, d, fresh, effect(d)); err == nil {
		t.Fatal("failed receipt committed")
	}
	count(t, d, 0)
	exec(t, d, "ALTER TABLE events.deliveries DROP CONSTRAINT deny_receipt")
	if err = events.Complete(ctx, d, fresh, effect(d)); err != nil {
		t.Fatal(err)
	}
	count(t, d, 1)
}

func TestRetriesAndDeadLetterReplay(t *testing.T) {
	t.Parallel()
	d := queue(t)
	ctx := t.Context()
	failure := errors.New("failure details must remain private")
	w := events.Worker{Database: d, Consumer: inbox, Handle: func(context.Context, contract.Envelope) error { return failure }}
	for attempt := 1; attempt <= events.MaxAttempts; attempt++ {
		err := w.Once(ctx)
		if attempt < events.MaxAttempts && !errors.Is(err, failure) {
			t.Fatal(attempt, err)
		}
		if attempt == events.MaxAttempts && !errors.Is(err, events.ErrDead) {
			t.Fatal(attempt, err)
		}
		if err = w.Once(ctx); !errors.Is(err, events.ErrEmpty) {
			t.Fatalf("retry without backoff %d: %v", attempt, err)
		}
		exec(t, d, "UPDATE events.deliveries SET available_at=clock_timestamp()-interval '1 second' WHERE state='ready'")
	}
	totals, items, err := events.Overview(ctx, d)
	if err != nil || len(totals) != 1 || totals[0].State != "dead" || len(items) != 1 || items[0].Attempts != events.MaxAttempts || items[0].Reason != "failed" {
		t.Fatal(totals, items, err)
	}
	item := items[0]
	exec(t, d, "ALTER TABLE audit.entries ADD CONSTRAINT deny_replay CHECK (action<>'events.replay')")
	if err = events.Replay(ctx, d, item.ID, item.Generation); err == nil {
		t.Fatal("replay without audit")
	}
	exec(t, d, "ALTER TABLE audit.entries DROP CONSTRAINT deny_replay")
	if err = events.Replay(ctx, d, item.ID, item.Generation); err != nil {
		t.Fatal(err)
	}
	if err = events.Replay(ctx, d, item.ID, item.Generation); !errors.Is(err, events.ErrStale) {
		t.Fatal(err)
	}
	w.Handle = effect(d)
	if err = w.Once(ctx); err != nil {
		t.Fatal(err)
	}
	count(t, d, 1)
}

func TestUnsupportedAndAbandonedDelivery(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := queue(t)
	exec(t, d, "UPDATE events.outbox SET schema_version=2")
	worker := events.Worker{Database: d, Consumer: inbox, Handle: func(context.Context, contract.Envelope) error {
		t.Fatal("unsupported envelope reached handler")
		return nil
	}}
	if err := worker.Once(ctx); !errors.Is(err, events.ErrDead) {
		t.Fatal(err)
	}
	_, items, err := events.Overview(ctx, d)
	if err != nil || len(items) != 1 || items[0].Reason != "unsupported" {
		t.Fatal(items, err)
	}
	exec(t, d, "UPDATE events.outbox SET schema_version=1")
	if err = events.Replay(ctx, d, items[0].ID, items[0].Generation); err != nil {
		t.Fatal(err)
	}
	for range events.MaxAttempts {
		l := claim(t, d)
		expire(t, d, l)
	}
	if _, err = events.Claim(ctx, d, inbox); !errors.Is(err, events.ErrDead) {
		t.Fatal(err)
	}
	_, items, err = events.Overview(ctx, d)
	if err != nil || len(items) != 1 || items[0].Reason != "expired" {
		t.Fatal(items, err)
	}
	count(t, d, 0)
}

func TestIndependentConsumerReceipts(t *testing.T) {
	t.Parallel()
	d := queue(t)
	ctx := t.Context()
	exec(t, d, "INSERT INTO events.routes(consumer,event_name) VALUES ('other','community.thread.published')")
	exec(t, d, "DELETE FROM events.deliveries")
	if err := events.Append(ctx, d.SQL(ctx), contract.CommunityThreadPublished, uuid.New(), 1, uuid.New()); err != nil {
		t.Fatal(err)
	}
	first := claim(t, d)
	other, err := events.Claim(ctx, d, "other")
	if err != nil {
		t.Fatal(err)
	}
	bad := first
	bad.Consumer = "other"
	if err = events.Complete(ctx, d, bad, effect(d)); !errors.Is(err, events.ErrStale) {
		t.Fatal(err)
	}
	if err = events.Complete(ctx, d, first, effect(d)); err != nil {
		t.Fatal(err)
	}
	if err = events.Complete(ctx, d, other, func(context.Context, contract.Envelope) error { panic("consumer failed") }); err == nil {
		t.Fatal("panic acknowledged")
	}
	if err = events.Fail(ctx, d, other, errors.New("temporary")); err != nil {
		t.Fatal(err)
	}
	totals, _, err := events.Overview(ctx, d)
	if err != nil || len(totals) != 2 || totals[0].State != "done" || totals[1].State != "ready" {
		t.Fatal(totals, err)
	}
	count(t, d, 1)
}
