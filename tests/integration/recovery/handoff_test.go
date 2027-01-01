package recovery_test

import (
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/app/maintenance"
	"github.com/campusos/CampusOS/internal/domains/identity"
	api "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/operations/backup"
	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/operations/restore"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func (s sourceData) approval(report restore.Report) restore.Approval {
	return restore.Approval{Path: s.path, Manifest: s.backup.Digest, Epoch: report.Epoch, Review: report.Review}
}

func phase(t *testing.T, cfg config.Config, want error) {
	t.Helper()
	pool := fixtures.Pool(t, cfg)
	defer pool.Close()
	if _, err := bootstrap.Check(t.Context(), pool); !errors.Is(err, want) {
		t.Fatalf("phase: got %v, want %v", err, want)
	}
}

func TestHandoffReviewAndActivation(t *testing.T) {
	s := stopped(t)
	cfg := fixtures.Database(t)
	report := s.restore(t, cfg)
	p := s.approval(report)
	ctx := t.Context()
	for _, bad := range []restore.Approval{
		{Path: s.path, Manifest: p.Manifest, Epoch: uuid.New(), Review: p.Review},
		{Path: s.path, Manifest: p.Manifest, Epoch: p.Epoch, Review: p.Manifest},
	} {
		if _, err := restore.Activate(ctx, s.cfg, cfg, bad, maintenance.InspectSnapshot); !errors.Is(err, restore.ErrApproval) {
			t.Fatal("wrong receipt", err)
		}
	}
	if _, err := restore.Activate(ctx, cfg, cfg, p, maintenance.InspectSnapshot); !errors.Is(err, restore.ErrSource) {
		t.Fatal("same instance", err)
	}
	if err := os.WriteFile(s.file(cfg.DataDir), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := restore.Activate(ctx, s.cfg, cfg, p, maintenance.InspectSnapshot); !errors.Is(err, backup.ErrObjects) {
		t.Fatal("corrupted volume", err)
	}
	if err := os.WriteFile(s.file(cfg.DataDir), s.data, 0600); err != nil {
		t.Fatal(err)
	}
	sourcePool := fixtures.Pool(t, s.cfg)
	if _, err := restore.Review(ctx, s.cfg, cfg, p, maintenance.InspectSnapshot); !errors.Is(err, db.ErrBusy) {
		t.Fatal("online source", err)
	}
	sourcePool.Close()
	checked, err := restore.Review(ctx, s.cfg, cfg, p, maintenance.InspectSnapshot)
	if err != nil || checked.SourceState != "active" || checked.TargetState != "quarantined" {
		t.Fatal("review", err)
	}
	phase(t, s.cfg, nil)
	phase(t, cfg, bootstrap.ErrQuarantined)
	result, err := restore.Activate(ctx, s.cfg, cfg, p, maintenance.InspectSnapshot)
	if err != nil || result.SourceState != "sealed" || result.TargetState != "active" {
		t.Fatal("activate", err)
	}
	phase(t, s.cfg, bootstrap.ErrSealed)
	phase(t, cfg, nil)
	if srv, err := app.Start(ctx, s.cfg); srv != nil || !errors.Is(err, bootstrap.ErrSealed) {
		t.Fatal("sealed source reopened", err)
	}
	server, err := app.Start(ctx, cfg)
	if err != nil {
		t.Fatal("successor failed to start", err)
	}
	if err = server.Stop(); err != nil {
		t.Fatal(err)
	}
	now := fixtures.Pool(t, cfg)
	accounts := identity.New(db.New(now))
	if _, err = accounts.Resolve(ctx, api.User, s.session.Token); err == nil {
		t.Fatal("old login valid after activation")
	}
	if _, err = accounts.SignIn(ctx, api.User, s.site.Reader.Login, s.site.Reader.Password); err != nil {
		t.Fatal("fresh login", err)
	}
	now.Close()
	if _, err = restore.Activate(ctx, s.cfg, cfg, p, maintenance.InspectSnapshot); !errors.Is(err, restore.ErrApproval) {
		t.Fatal("activation replay", err)
	}
}

func TestHandoffRejectsSourceAndTargetDrift(t *testing.T) {
	ctx := t.Context()
	s := stopped(t)
	cfg := fixtures.Database(t)
	p := s.approval(s.restore(t, cfg))
	mutate := func(c config.Config, sql string) {
		t.Helper()
		pool := fixtures.Pool(t, c)
		defer pool.Close()
		tag, err := pool.Exec(ctx, sql)
		if err != nil || tag.RowsAffected() == 0 {
			t.Fatal("fixture mutation failed", err)
		}
	}
	activate := func(want error) {
		t.Helper()
		if _, err := restore.Activate(ctx, s.cfg, cfg, p, maintenance.InspectSnapshot); !errors.Is(err, want) {
			t.Fatal("accepted drift", err, want)
		}
		phase(t, s.cfg, nil)
		phase(t, cfg, bootstrap.ErrQuarantined)
	}
	mutate(cfg, `UPDATE identity.accounts SET enabled=false WHERE login='reader'`)
	activate(restore.ErrApproval)
	mutate(cfg, `UPDATE identity.accounts SET enabled=true WHERE login='reader'`)
	// Re-enabling cannot restore the device epoch. That drift too must block
	// activation. Restore the disposable fixture exactly for source-side checks.
	activate(restore.ErrApproval)
	mutate(cfg, `UPDATE identity.accounts SET personal_epoch=personal_epoch-1 WHERE login='reader'`)
	mutate(s.cfg, `UPDATE identity.recovery_contacts SET enabled=false`)
	activate(restore.ErrDifferent)
	mutate(s.cfg, `UPDATE identity.recovery_contacts SET enabled=true`)
	mutate(s.cfg, `UPDATE connectors.deliveries SET state='sent' WHERE state='sending'`)
	activate(restore.ErrDifferent)
	mutate(s.cfg, `UPDATE connectors.deliveries SET state='sending' WHERE state='sent' AND id IN (SELECT delivery_id FROM connectors.attempts WHERE finished_at IS NULL)`)
	mutate(s.cfg, `INSERT INTO community.boards(name)VALUES('新增变更')`)
	activate(restore.ErrDifferent)
	mutate(s.cfg, `DELETE FROM community.boards WHERE name='新增变更'`)
	mutate(s.cfg, `DELETE FROM identity.challenges`)
	activate(restore.ErrDifferent)
}

func TestHandoffTwoRestoresOnlyOneSuccessor(t *testing.T) {
	s := stopped(t)
	ctx := t.Context()
	targets := []config.Config{fixtures.Database(t), fixtures.Database(t)}
	proof := []restore.Approval{s.approval(s.restore(t, targets[0])), s.approval(s.restore(t, targets[1]))}
	var group sync.WaitGroup
	start := make(chan struct{})
	results := make([]error, 2)
	for i := range targets {
		group.Go(func() {
			<-start
			_, results[i] = restore.Activate(ctx, s.cfg, targets[i], proof[i], maintenance.InspectSnapshot)
		})
	}
	close(start)
	group.Wait()
	if (results[0] == nil) == (results[1] == nil) {
		t.Fatal("expected one winner", results)
	}
	for i, err := range results {
		if err == nil {
			phase(t, targets[i], nil)
			continue
		}
		if !errors.Is(err, db.ErrBusy) && !errors.Is(err, bootstrap.ErrSealed) {
			t.Fatal(err)
		}
		if _, err = restore.Activate(ctx, s.cfg, targets[i], proof[i], maintenance.InspectSnapshot); !errors.Is(err, bootstrap.ErrSealed) {
			t.Fatal("sealed source reused", err)
		}
		phase(t, targets[i], bootstrap.ErrQuarantined)
	}
	phase(t, s.cfg, bootstrap.ErrSealed)
}

// A read-only target lets the source commit its seal, then rejects the
// activation update. Retry with the original proof must resume the handoff.
func TestHandoffAfterSourceCommit(t *testing.T) {
	ctx := t.Context()
	s := stopped(t)
	cfg := fixtures.Database(t)
	proof := s.approval(s.restore(t, cfg))
	readOnly := cfg
	readOnly.DatabaseURL += "&default_transaction_read_only=on"
	if _, err := restore.Activate(ctx, s.cfg, readOnly, proof, maintenance.InspectSnapshot); err == nil {
		t.Fatal("read-only target accepted writes")
	}
	phase(t, s.cfg, bootstrap.ErrSealed)
	phase(t, cfg, bootstrap.ErrQuarantined)
	checked, err := restore.Review(ctx, s.cfg, cfg, proof, maintenance.InspectSnapshot)
	if err != nil || checked.SourceState != "sealed" || checked.TargetState != "quarantined" {
		t.Fatal("cannot inspect interrupted activation", err)
	}
	result, err := restore.Activate(ctx, s.cfg, cfg, proof, maintenance.InspectSnapshot)
	if err != nil || result.TargetState != "active" {
		t.Fatal("retry", err)
	}
	pool := fixtures.Pool(t, s.cfg)
	var count int
	if err = pool.QueryRow(ctx, "SELECT count(*) FROM audit.entries WHERE action='instance.seal' AND resource_id=$1", proof.Epoch).Scan(&count); err != nil || count != 1 {
		t.Fatal("sealed twice", err, count)
	}
}
