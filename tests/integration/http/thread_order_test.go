package http_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// orderedThreadCommands observes the sessions actually waiting on the
// thread. The HTTP clients use the real connection pool and transaction.
func (s instance) orderedThreadCommands(t *testing.T, id uuid.UUID, first, second func() <-chan int) (int, int) {
	t.Helper()
	return s.orderedOnRow(t, "SELECT id FROM community.threads WHERE id=$1 FOR UPDATE", id, first, second)
}

func (s instance) orderedOnRow(t *testing.T, lock string, id uuid.UUID, first, second func() <-chan int) (int, int) {
	t.Helper()
	ctx := t.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, lock, id); err != nil {
		t.Fatal(err)
	}
	// Enqueue each real HTTP operation behind the same row. A blocked
	// transaction must be observed before starting the next request.
	wait := func(n int) {
		t.Helper()
		for limit := time.Now().Add(6 * time.Second); time.Now().Before(limit); {
			var waiting int
			// The second client may open a new backend after the first poll.
			if _, err := tx.Exec(ctx, "SELECT pg_stat_clear_snapshot()"); err != nil {
				t.Fatal(err)
			}
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity WHERE datname=current_database()
      AND cardinality(pg_blocking_pids(pid))>0`).Scan(&waiting); err != nil {
				t.Fatal(err)
			}
			if waiting >= n {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("missing lock wait", n)
	}
	a := first()
	wait(1)
	b := second()
	wait(2)
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	return <-a, <-b
}
