package recovery_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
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

type sourceData struct {
	cfg     config.Config
	path    string
	backup  backup.Report
	key     string
	data    []byte
	session api.Session
	site    fixtures.Campus
}

func stopped(t *testing.T) sourceData {
	t.Helper()
	cfg, pool := fixtures.Instance(t)
	site, session := fixtures.Interrupted(t, pool)
	raw := bytes.Repeat([]byte("阿尔法\n\t期末\r\n"), 131072)
	key := original(t, pool, cfg.DataDir, site.Reader.Account.ID, raw)
	pool.Close()
	path := filepath.Join(t.TempDir(), "snapshot")
	exported, err := backup.Create(t.Context(), cfg, path, maintenance.InspectSnapshot)
	if err != nil {
		t.Fatal(err)
	}
	return sourceData{cfg, path, exported, key.String(), raw, session, site}
}

func (s sourceData) restore(t *testing.T, target config.Config) restore.Report {
	t.Helper()
	report, err := restore.Restore(t.Context(), target, s.path, s.backup.Digest, maintenance.InspectSnapshot, maintenance.RecoveryPolicy())
	if err != nil {
		t.Fatal("restore", err)
	}
	if report.Snapshot != s.backup.Manifest.ID || report.SourceEpoch != s.backup.Manifest.Epoch || report.Epoch == report.SourceEpoch || report.Epoch == uuid.Nil || report.State != "quarantined" || len(report.Review) != 64 || report.Changes["identity.sessions"] != 1 || report.Objects != 1 {
		t.Fatal("incorrect restoration report")
	}
	return report
}

func (s sourceData) file(root string) string {
	return filepath.Join(root, "objects", s.key[:2], s.key+".bin")
}

func TestRestoreIsolatedTarget(t *testing.T) {
	ctx := t.Context()
	s := stopped(t)
	target := fixtures.Database(t)
	report := s.restore(t, target)
	if server, err := app.Start(ctx, target); server != nil || !errors.Is(err, bootstrap.ErrQuarantined) {
		t.Fatal("restored service started without approval", err)
	}
	pool := fixtures.Pool(t, target)
	if _, err := bootstrap.Apply(ctx, pool); !errors.Is(err, bootstrap.ErrQuarantined) {
		t.Fatal("init bypassed quarantine", err)
	}
	accounts := identity.New(db.New(pool))
	if _, err := accounts.Resolve(ctx, api.User, s.session.Token); err == nil {
		t.Fatal("old session survived")
	}
	var valid bool
	err := pool.QueryRow(ctx, `SELECT
 (SELECT count(*)=1 FROM audit.entries WHERE action='instance.quarantine' AND resource_id=$1)
 AND (SELECT count(*)=1 FROM documents.versions v JOIN assets.bindings b ON v.binding_id=b.id AND v.object_id=b.object_id AND b.source='documents')
 AND (SELECT count(*)=1 FROM inference.runs WHERE state='unknown')
 AND (SELECT count(*)=1 FROM inference.admin_scenes WHERE NOT enabled AND approved_by IS NULL AND revision=2)
 AND (SELECT count(DISTINCT state)=2 FROM inference.admin_runs WHERE state IN ('unknown','cancelled'))
 AND NOT EXISTS(SELECT FROM extensions.admin_approvals WHERE active)
 AND (SELECT count(*)=1 FROM extensions.admin_installations WHERE status='disabled' AND revision=2 AND grant_epoch=2)
 AND (SELECT count(*)=2 FROM connectors.mail_queue WHERE state='unknown')
 AND (SELECT count(*)=2 FROM connectors.deliveries WHERE state='unknown')
 AND (SELECT count(*)=1 FROM extensions.installations WHERE status='disabled' AND revision=2)
 AND (SELECT count(*)=1 FROM knowledge.document_grants WHERE mode='off' AND revision=2)`, report.Epoch).Scan(&valid)
	if err != nil || !valid {
		t.Fatal("restored facts inconsistent", err)
	}
	pool.Close()
	raw, err := os.ReadFile(s.file(target.DataDir))
	if err != nil || !bytes.Equal(s.data, raw) {
		t.Fatal("file not restored", err)
	}
	target.DataDir = t.TempDir()
	if _, err = restore.Restore(ctx, target, s.path, s.backup.Digest, maintenance.InspectSnapshot, maintenance.RecoveryPolicy()); !errors.Is(err, bootstrap.ErrNotEmpty) {
		t.Fatal("target reused", err)
	}
	if _, err = restore.Restore(ctx, s.cfg, s.path, s.backup.Digest, maintenance.InspectSnapshot, maintenance.RecoveryPolicy()); !errors.Is(err, bootstrap.ErrNotEmpty) {
		t.Fatal("source accepted", err)
	}
}

func TestRestoreErrorsRollbackSchemaAndPreserveFiles(t *testing.T) {
	s := stopped(t)
	ctx := t.Context()
	target := fixtures.Database(t)
	expectEmpty := func() {
		t.Helper()
		pool := fixtures.Pool(t, target)
		defer pool.Close()
		if _, err := bootstrap.Check(ctx, pool); !errors.Is(err, bootstrap.ErrUninitialized) {
			t.Fatal("failed restore initialized database", err)
		}
	}
	fault := errors.New("late failure")
	broken := maintenance.RecoveryPolicy()
	broken.Connectors = func(context.Context, *db.Maintenance) error { return fault }
	if _, err := restore.Restore(ctx, target, s.path, s.backup.Digest, maintenance.InspectSnapshot, broken); !errors.Is(err, fault) {
		t.Fatal(err)
	}
	expectEmpty()
	sentinel := filepath.Join(target.DataDir, "existing.txt")
	if err := os.WriteFile(sentinel, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := restore.Restore(ctx, target, s.path, s.backup.Digest, maintenance.InspectSnapshot, maintenance.RecoveryPolicy()); !errors.Is(err, restore.ErrDirectory) {
		t.Fatal("nonempty root accepted", err)
	}
	if raw, err := os.ReadFile(sentinel); err != nil || string(raw) != "keep" {
		t.Fatal("existing file changed", err)
	}
	expectEmpty()
	if err := os.Remove(s.file(s.path)); err != nil {
		t.Fatal(err)
	}
	if _, err := restore.Restore(ctx, target, s.path, s.backup.Digest, maintenance.InspectSnapshot, maintenance.RecoveryPolicy()); !errors.Is(err, backup.ErrInvalid) {
		t.Fatal("missing original", err)
	}
	expectEmpty()
}

func TestTextOnlyRecovery(t *testing.T) {
	ctx := t.Context()
	cfg, pool := fixtures.Instance(t)
	pool.Close()
	cfg.DataDir = ""
	path := filepath.Join(t.TempDir(), "text")
	report, err := backup.Create(ctx, cfg, path, maintenance.InspectSnapshot)
	if err != nil {
		t.Fatal(err)
	}
	cfg = fixtures.Database(t)
	cfg.DataDir = ""
	restored, err := restore.Restore(ctx, cfg, path, report.Digest, maintenance.InspectSnapshot, maintenance.RecoveryPolicy())
	if err != nil || restored.Objects != 0 || restored.State != "quarantined" {
		t.Fatal("empty installation failed", err)
	}
}
