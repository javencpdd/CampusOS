package recovery_test

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/campusos/CampusOS/internal/app/maintenance"
	"github.com/campusos/CampusOS/internal/operations/backup"
	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/operations/restore"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestRestoreRejectsWrongReleaseBeforeLoading(t *testing.T) {
	ctx := t.Context()
	cfg, p := fixtures.Instance(t)
	p.Close()
	cfg.DataDir = ""
	path := filepath.Join(t.TempDir(), "text")
	report, err := backup.Create(ctx, cfg, path, maintenance.InspectSnapshot)
	if err != nil {
		t.Fatal(err)
	}
	target := fixtures.Database(t)
	target.DataDir = ""
	for _, change := range []func(*backup.Manifest){
		func(m *backup.Manifest) { m.Schema++ },
		func(m *backup.Manifest) { m.Application = "unsupported" },
		func(m *backup.Manifest) { m.PostgreSQL++ },
		func(m *backup.Manifest) { m.Revision = "other-revision" },
		func(m *backup.Manifest) { m.Collation += "_other" },
	} {
		other := report.Manifest
		change(&other)
		bytes, err := json.MarshalIndent(other, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		bytes = append(bytes, '\n')
		if err = os.WriteFile(filepath.Join(path, "manifest.json"), bytes, 0600); err != nil {
			t.Fatal(err)
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(bytes))
		if _, err = restore.Restore(ctx, target, path, digest, maintenance.InspectSnapshot, maintenance.RecoveryPolicy()); !errors.Is(err, backup.ErrVersion) {
			t.Fatalf("version mismatch accepted: %v", err)
		}
	}
	if _, err = bootstrap.Check(ctx, fixtures.Pool(t, target)); !errors.Is(err, bootstrap.ErrUninitialized) {
		t.Fatal("modified target during mismatch", err)
	}
}
