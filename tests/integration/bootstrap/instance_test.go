package bootstrap_test

import (
	"errors"
	"testing"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestMaintenanceFence(t *testing.T) {
	cfg, initial := fixtures.Instance(t)
	cfg.MaxConnections = 1
	ctx := t.Context()
	initial.Close()
	s, err := app.Start(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	if p, err := db.OpenMaintenance(ctx, cfg); !errors.Is(err, db.ErrBusy) || p != nil {
		t.Fatalf("live service admitted maintenance: %v", err)
	}
	if err = s.Stop(); err != nil {
		t.Fatal(err)
	}
	exclusive, err := db.OpenMaintenance(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer exclusive.Close()
	if exclusive.Config().MaxConns != 1 {
		t.Fatal("exclusive pool must not open a second connection")
	}
	if p, err := db.Open(ctx, cfg); !errors.Is(err, db.ErrBusy) || p != nil {
		t.Fatal("writer admitted during maintenance", err)
	}
	if p, err := db.OpenMaintenance(ctx, cfg); !errors.Is(err, db.ErrBusy) || p != nil {
		t.Fatal("two concurrent maintenance commands", err)
	}
	if s, err := app.Start(ctx, cfg); !errors.Is(err, db.ErrBusy) || s != nil {
		t.Fatal("service admitted during maintenance", err)
	}
	other, p := fixtures.Instance(t)
	if _, err = bootstrap.Check(ctx, p); err != nil || other.DatabaseURL == cfg.DatabaseURL {
		t.Fatal("fence should be database local", err)
	}
	exclusive.Close()
	s, err = app.Start(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Stop(); err != nil {
		t.Fatal(err)
	}
}

func TestInstanceEpochRefusesStaleConnectionsAndWrites(t *testing.T) {
	cfg, pool := fixtures.Instance(t)
	ctx := t.Context()
	original, err := bootstrap.Check(ctx, pool)
	if err != nil || original.Instance.Active() != nil {
		t.Fatal("missing active instance", err)
	}
	online, err := db.OpenService(ctx, cfg, bootstrap.Admission())
	if err != nil {
		t.Fatal(err)
	}
	defer online.Close()
	if _, err = pool.Exec(ctx, `UPDATE operations.instance SET epoch=gen_random_uuid()`); err != nil {
		t.Fatal(err)
	}
	online.Reset()
	if err = online.Ping(ctx); !errors.Is(err, bootstrap.ErrChanged) {
		t.Fatalf("stale service rejoined a new epoch: %v", err)
	}
	for _, tc := range []struct {
		state string
		want  error
	}{{"sealed", bootstrap.ErrSealed}, {"quarantined", bootstrap.ErrQuarantined}} {
		if _, err = pool.Exec(ctx, `UPDATE operations.instance SET state=$1,snapshot_id=gen_random_uuid(),manifest_digest=repeat('a',64),counterpart=gen_random_uuid()`, tc.state); err != nil {
			t.Fatal(err)
		}
		if _, err = bootstrap.Check(ctx, pool); !errors.Is(err, tc.want) {
			t.Errorf("check %s: %v", tc.state, err)
		}
		if _, err = bootstrap.Apply(ctx, pool); !errors.Is(err, tc.want) {
			t.Errorf("init %s: %v", tc.state, err)
		}
		if s, err := app.Start(ctx, cfg); !errors.Is(err, tc.want) || s != nil {
			t.Errorf("service %s: %v", tc.state, err)
		}
	}
}
