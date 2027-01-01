package fixtures

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
)

func Pool(t testing.TB, cfg config.Config) *pgxpool.Pool {
	t.Helper()
	pool, err := db.Open(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func Instance(t testing.TB) (config.Config, *pgxpool.Pool) {
	t.Helper()
	cfg := Database(t)
	pool := Pool(t, cfg)
	if _, err := bootstrap.Apply(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	return cfg, pool
}
