package bootstrap_test

import (
	"errors"
	"testing"

	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/migrations/modular"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestUpgradeFromFirstReleaseAndFailedBatch(t *testing.T) {
	cfg := fixtures.Database(t)
	pool := fixtures.Pool(t, cfg)
	ctx := t.Context()
	chain, err := modular.Chain()
	if err != nil || len(chain) < 3 {
		t.Fatal("missing migration history")
	}
	if _, err = bootstrap.RunTestChain(ctx, pool, true, chain[:2]); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, "INSERT INTO community.boards(name) VALUES('保留版块')"); err != nil {
		t.Fatal(err)
	}
	if _, err = bootstrap.Check(ctx, pool); !errors.Is(err, bootstrap.ErrPending) {
		t.Fatalf("accepted pending migration: %v", err)
	}
	broken := append([]modular.Step{}, chain...)
	broken[len(broken)-1].SQL += "\nSELECT 1/0;"
	if _, err = bootstrap.RunTestChain(ctx, pool, true, broken); err == nil {
		t.Fatal("accepted faulty batch")
	}
	var unchanged bool
	if err = pool.QueryRow(ctx, `SELECT to_regclass('commands.receipts') IS NULL
   AND (SELECT max(version) FROM operations.schema_history)=2`).Scan(&unchanged); err != nil || !unchanged {
		t.Fatal("partial schema upgrade")
	}
	state, err := bootstrap.Apply(ctx, pool)
	if err != nil || state.Applied != len(chain)-2 {
		t.Fatalf("retry: %+v %v", state, err)
	}
	if _, err = bootstrap.Check(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = pool.QueryRow(ctx, "SELECT count(*) FROM community.boards WHERE name='保留版块'").Scan(&count); err != nil || count != 1 {
		t.Fatal("lost pre-upgrade data")
	}
}

func TestKnowledgeBackfillStartsTwoResumableScans(t *testing.T) {
	pool := fixtures.Pool(t, fixtures.Database(t))
	ctx := t.Context()
	chain, err := modular.Chain()
	if err != nil || len(chain) < 23 {
		t.Fatal("missing knowledge index migration")
	}
	if _, err = bootstrap.RunTestChain(ctx, pool, true, chain[:22]); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `INSERT INTO events.outbox(name,schema_version,resource_id,resource_version,correlation_id)
 SELECT 'knowledge.material.changed',1,gen_random_uuid(),1,gen_random_uuid() FROM generate_series(1,100)`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err = bootstrap.RunTestChain(ctx, pool, true, chain[:23]); err != nil {
			t.Fatal(err)
		}
		var count, active int
		if err = pool.QueryRow(ctx, `SELECT count(*) FROM events.deliveries WHERE consumer='knowledge'`).Scan(&count); err != nil || count != 2 {
			t.Fatal("unbounded or duplicate backfill", count, err)
		}
		if err = pool.QueryRow(ctx, `SELECT count(DISTINCT r.kind) FROM knowledge.index_runs r
  JOIN events.outbox e ON e.resource_id=r.id AND e.resource_version=r.revision
  JOIN events.deliveries d ON d.event_id=e.event_id AND d.consumer='knowledge'
  WHERE NOT r.finished AND d.state='ready' AND e.name='knowledge.index.requested'`).Scan(&active); err != nil || active != 2 {
			t.Fatal(active, err)
		}
	}
}

func TestUpgradeRegistrationDefaultsPreserveAccounts(t *testing.T) {
	ctx := t.Context()
	pool := fixtures.Pool(t, fixtures.Database(t))
	chain, err := modular.Chain()
	if err != nil || len(chain) < 41 {
		t.Fatal("missing registration migration")
	}
	if _, err := bootstrap.RunTestChain(ctx, pool, true, chain[:40]); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO identity.accounts(kind,login,display_name,password_hash)
	 VALUES('user','existing','原有成员',repeat('x',60))`); err != nil {
		t.Fatal(err)
	}
	state, err := bootstrap.RunTestChain(ctx, pool, true, chain[:41])
	if err != nil || state.Applied != 1 {
		t.Fatalf("upgrade: %+v %v", state, err)
	}
	var ok bool
	if err := pool.QueryRow(ctx, `SELECT (SELECT mode='email' AND revision=1 FROM identity.registration_policy WHERE singleton)
	  AND EXISTS(SELECT FROM identity.accounts WHERE login='existing' AND enabled AND display_name='原有成员')`).Scan(&ok); err != nil || !ok {
		t.Fatalf("upgrade defaults or account changed: %v", err)
	}
}
