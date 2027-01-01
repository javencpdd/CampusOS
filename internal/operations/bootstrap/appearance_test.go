package bootstrap_test

import (
	"testing"

	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/migrations/modular"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestKeepExistingAppearanceOnUpgrade(t *testing.T) {
	ctx := t.Context()
	pool := fixtures.Pool(t, fixtures.Database(t))
	chain, err := modular.Chain()
	if err != nil || len(chain) < 33 {
		t.Fatal(err)
	}
	if _, err = bootstrap.RunTestChain(ctx, pool, true, chain[:31]); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `WITH t AS (INSERT INTO appearance.themes(id,revision) VALUES(gen_random_uuid(),1) RETURNING id),
 p AS (INSERT INTO appearance.releases(theme_id,revision,name,accent,corners,enabled)
 SELECT id,1,'旧配色','#194477','soft',true FROM t RETURNING theme_id),
 a AS (INSERT INTO space.profiles(owner_id,theme_id,bio) SELECT gen_random_uuid(),theme_id,'保留简介' FROM p)
 UPDATE appearance.site SET theme_id=(SELECT theme_id FROM p)`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err = bootstrap.Apply(ctx, pool); err != nil {
			t.Fatal(err)
		}
		var ok bool
		if err = pool.QueryRow(ctx, `SELECT count(*)=1 FROM appearance.site s
   JOIN appearance.releases r ON r.theme_id=s.theme_id JOIN space.profiles p ON p.theme_id=r.theme_id
   WHERE r.name='旧配色' AND r.edition_id IS NULL AND p.bio='保留简介' AND NOT p.members AND p.presentation='{}'::jsonb AND s.admin_theme_id IS NULL AND s.space_theme_id IS NULL`).Scan(&ok); err != nil || !ok {
			t.Fatal("lost existing palette", err)
		}
	}
}
