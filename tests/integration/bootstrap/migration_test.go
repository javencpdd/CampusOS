package bootstrap_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/migrations/modular"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestConcurrentInitializationIsExplicitAndIdempotent(t *testing.T) {
	cfg := fixtures.Database(t)
	pool := fixtures.Pool(t, cfg)
	ctx := t.Context()
	if _, err := bootstrap.Check(ctx, pool); !errors.Is(err, bootstrap.ErrUninitialized) {
		t.Fatalf("empty status %v", err)
	}
	if server, err := app.Start(ctx, cfg); err == nil {
		server.Stop()
		t.Fatal("started with empty database")
	}
	if _, err := bootstrap.Check(ctx, pool); !errors.Is(err, bootstrap.ErrUninitialized) {
		t.Fatalf("startup mutated database: %v", err)
	}
	chain, err := modular.Chain()
	if err != nil {
		t.Fatal(err)
	}
	var applied atomic.Int32
	var group sync.WaitGroup
	for range 5 {
		group.Go(func() {
			state, err := bootstrap.Apply(ctx, pool)
			if err != nil {
				t.Error(err)
				return
			}
			if state.Version != len(chain) {
				t.Errorf("version %d", state.Version)
			}
			applied.Add(int32(state.Applied))
		})
	}
	group.Wait()
	if int(applied.Load()) != len(chain) {
		t.Fatalf("applied=%d", applied.Load())
	}
	if state, err := bootstrap.Apply(ctx, pool); err != nil || state.Applied != 0 {
		t.Fatalf("repeat: %+v %v", state, err)
	}
	if _, err := bootstrap.Check(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"identity.accounts", "identity.sessions", "community.threads", "community.boards", "audit.entries", "commands.receipts", "events.outbox"} {
		var anyRows bool
		if err := pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM "+table+")").Scan(&anyRows); err != nil || anyRows {
			t.Fatalf("unexpected seed or missing table %s: %v", table, err)
		}
	}
}

func TestRejectExistingDatabaseAndPreserveData(t *testing.T) {
	for _, sql := range []string{
		"CREATE TABLE public.schema_migrations (version text); INSERT INTO public.schema_migrations VALUES ('000038')",
		"CREATE SCHEMA unrelated",
		"CREATE TYPE public.color AS ENUM ('blue')",
	} {
		cfg := fixtures.Database(t)
		pool := fixtures.Pool(t, cfg)
		if _, err := pool.Exec(t.Context(), sql); err != nil {
			t.Fatal(err)
		}
		if _, err := bootstrap.Apply(t.Context(), pool); !errors.Is(err, bootstrap.ErrNotEmpty) {
			t.Fatalf("%s: %v", sql, err)
		}
		var clean bool
		if err := pool.QueryRow(t.Context(), "SELECT to_regnamespace('operations') IS NULL").Scan(&clean); err != nil || !clean {
			t.Fatalf("modified existing schema: %v", err)
		}
	}
}

func TestRejectStructuralAndHistoryDrift(t *testing.T) {
	for name, sql := range map[string]string{
		"checksum": "UPDATE operations.schema_history SET checksum=repeat('0',64) WHERE version=1",
		"gap":      "DELETE FROM operations.schema_history WHERE version=1",
		"unknown":  "INSERT INTO operations.schema_history(version,name,checksum,structure) VALUES(9999,'future',repeat('a',64),repeat('b',64))",
		"column":   "ALTER TABLE community.threads ADD COLUMN untracked integer",
		"index":    "DROP INDEX community.threads_by_author",
		"check":    "ALTER TABLE identity.accounts DROP CONSTRAINT accounts_kind_check",
	} {
		t.Run(name, func(t *testing.T) {
			cfg, pool := fixtures.Instance(t)
			if _, err := pool.Exec(t.Context(), sql); err != nil {
				t.Fatal(err)
			}
			if _, err := bootstrap.Check(t.Context(), pool); !errors.Is(err, bootstrap.ErrDrift) {
				t.Fatalf("check: %v", err)
			}
			if _, err := bootstrap.Apply(t.Context(), pool); !errors.Is(err, bootstrap.ErrDrift) {
				t.Fatalf("apply: %v", err)
			}
			if s, err := app.Start(t.Context(), cfg); err == nil {
				s.Stop()
				t.Fatal("started on changed schema")
			}
		})
	}
}
