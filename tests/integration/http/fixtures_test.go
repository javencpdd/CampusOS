package http_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

type instance struct {
	root string
	pool *pgxpool.Pool
	data fixtures.Campus
}

func start(t *testing.T) instance {
	t.Helper()
	return startConfigured(t, func(*config.Config) {})
}

// A machine may expose dozens of CPUs, but each disposable HTTP instance
// has two connection pools plus a maintenance connection. Bound independent
// fixtures without restricting any request concurrency within a test.
var instanceSlots = make(chan struct{}, 5)

func startConfigured(t *testing.T, configure func(*config.Config)) instance {
	t.Helper()
	select {
	case instanceSlots <- struct{}{}:
		t.Cleanup(func() { <-instanceSlots })
	case <-t.Context().Done():
		t.Fatal(t.Context().Err())
	}
	cfg, pool := fixtures.Instance(t)
	configure(&cfg)
	data, err := fixtures.Seed(t.Context(), db.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	server, err := app.Start(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := server.Stop(); err != nil {
			t.Error(err)
		}
	})
	return instance{"http://" + server.Addr().String(), pool, data}
}

func (s instance) signedIn(t *testing.T, p fixtures.Person) browser {
	t.Helper()
	b := newBrowser(t, s.root)
	b.request(t, "POST", "/api/session", credentials(p), 200)
	return b
}

func (s instance) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := s.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}
