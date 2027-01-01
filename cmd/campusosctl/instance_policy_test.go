package main

import (
	"context"
	"errors"
	"maps"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/app/maintenance"
	"github.com/campusos/CampusOS/internal/domains/identity"
	api "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestRestoreQuarantineIsAtomicAndRequiresMaintenance(t *testing.T) {
	ctx := t.Context()
	cfg, pool := fixtures.Instance(t)
	_, session := fixtures.Interrupted(t, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO identity.registration_challenges(id,address_digest,token_digest)
 VALUES(gen_random_uuid(), decode(repeat('aa',32),'hex'), decode(repeat('bb',32),'hex'))`); err != nil {
		t.Fatal(err)
	}
	policy := maintenance.RecoveryPolicy()
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		_, err := policy.Quarantine(ctx, tx)
		return err
	})
	if !errors.Is(err, db.ErrBusy) {
		t.Fatal("accepted online connection", err)
	}
	pool.Close()
	offline, err := db.OpenMaintenance(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer offline.Close()
	injected := errors.New("interrupted")
	broken := policy
	broken.Connectors = func(context.Context, *db.Maintenance) error { return injected }
	err = pgx.BeginFunc(ctx, offline, func(tx pgx.Tx) error { _, err := broken.Quarantine(ctx, tx); return err })
	if !errors.Is(err, injected) {
		t.Fatal(err)
	}
	accounts := identity.New(db.New(offline))
	if _, err = accounts.Resolve(ctx, api.User, session.Token); err != nil {
		t.Fatal("partial quarantine after rollback", err)
	}
	var pending bool
	if err := offline.QueryRow(ctx, "SELECT canceled_at IS NULL FROM identity.registration_challenges").Scan(&pending); err != nil || !pending {
		t.Fatal("registration challenge was not retained after rollback", err)
	}

	expected := map[string]int64{
		"identity.personal_policy": 1, "identity.personal_keys": 1, "identity.personal_tokens": 1, "identity.personal_downloads": 1,
		"identity.sessions": 1, "identity.contacts": 1, "identity.challenges": 1,
		"identity.registration_challenges": 1,
		"inference.admin_scenes":           1, "inference.admin_runs": 2,
		"extensions.admin_approvals": 1, "extensions.admin_installations": 1,
		"inference.policy": 1, "inference.cancelled": 1, "inference.unknown": 1,
		"events.leases": 2, "knowledge.documents": 1, "knowledge.permits": 1,
		"extensions.installations": 1, "extensions.permissions": 1, "extensions.consents": 1,
		"connectors.bindings": 1, "connectors.subscriptions": 1, "connectors.attempts": 1, "connectors.skipped": 1,
		"connectors.unknown": 2, "connectors.mail_discarded": 1, "connectors.mail_unknown": 2,
	}
	for i := 0; i < 2; i++ {
		err = pgx.BeginFunc(ctx, offline, func(tx pgx.Tx) error {
			counts, err := policy.Quarantine(ctx, tx)
			if err == nil && !maps.Equal(counts, expected) {
				t.Errorf("run %d, got %v expected %v", i, counts, expected)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		for k := range expected {
			expected[k] = 0
		}
	}
	if _, err = accounts.Resolve(ctx, api.User, session.Token); err == nil {
		t.Error("old session accepted")
	}
	var ok bool
	err = offline.QueryRow(ctx, `SELECT
 (SELECT count(*)=1 FROM inference.runs WHERE state='completed')
 AND NOT EXISTS(SELECT FROM inference.admin_scenes WHERE enabled)
 AND NOT EXISTS(SELECT FROM inference.admin_runs WHERE state IN ('sending','reserved'))
 AND NOT EXISTS(SELECT FROM extensions.admin_installations WHERE status IN ('enabled','approved'))
 AND NOT EXISTS(SELECT FROM extensions.admin_approvals WHERE active)
 AND (SELECT count(*)=1 FROM connectors.mail_queue WHERE state='accepted')
 AND NOT EXISTS (SELECT FROM connectors.mail_queue WHERE sealed IS NOT NULL)
 AND (SELECT count(*)=1 FROM identity.registration_challenges WHERE canceled_at IS NOT NULL)
 AND (SELECT count(*)=1 FROM connectors.deliveries WHERE state='sent')
 AND NOT EXISTS (SELECT FROM events.deliveries WHERE state='leased' OR consumer='connectors' AND state='ready')
 AND (SELECT count(*)=1 FROM events.deliveries WHERE state='done')
 AND (SELECT count(*)=1 FROM events.deliveries WHERE state='ready' AND consumer='knowledge' AND generation=2)
 AND (SELECT count(*)=1 FROM extensions.packages)
 AND NOT EXISTS (SELECT FROM extensions.installations WHERE status='enabled')`).Scan(&ok)
	if err != nil || !ok {
		t.Fatal("damaged receipt, grant, lease or original", err)
	}
}
