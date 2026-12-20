package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func clearMaintenanceConnectionEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("CAMPUSOS_SKIP_DOTENV", "true")
	t.Setenv("CAMPUSOS_DATABASE_PROFILE", "postgresql")
	for _, key := range []string{"DATABASE_DSN", "DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD", "POSTGRES_PORT", "POSTGRES_PASSWORD"} {
		t.Setenv(key, "")
	}
}

func layoutFixture(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	clearMaintenanceConnectionEnvironment(t)
	for _, key := range []string{"CAMPUSOS_MANAGED_ENV_FILE", "CAMPUSOS_DATABASE_BACKUP_DIR", "PLUGIN_DATA_DIR", "PLUGINS_DIR", "MODULES_DIR", "MODULE_DATA_DIR", "RESOURCE_DIR", "MIGRATIONS_DIR", "KNOWLEDGE_PRIVATE_KEY_DIR"} {
		t.Setenv(key, "")
	}
	os.Mkdir("migrations", 0700)
	os.Mkdir("modules", 0700)
	t.Setenv("DATABASE_DSN", "postgres://owned:must-not-print-connection-password@invalid.example/unused")
}
func TestStorageLayoutDescribesOnlyRootsAndNoCredentialsOrWrites(t *testing.T) {
	layoutFixture(t)
	var out, errout bytes.Buffer
	if n := run([]string{"storage", "layout", "--check"}, &out, &errout); n != 0 {
		t.Fatal(n, errout.String())
	}
	var body map[string]any
	if json.Unmarshal(out.Bytes(), &body) != nil || body["read_only"] != true || body["canonical_restore_ready"] != true {
		t.Fatal("bad layout metadata")
	}
	if strings.Contains(out.String(), "must-not-print") || strings.Contains(out.String(), "postgres://") {
		t.Fatal("connection secret escaped")
	}
	if _, e := os.Stat("data"); !os.IsNotExist(e) {
		t.Fatal("inspector created storage")
	}
}
func TestStorageLayoutProducesSafeNULFramedCanonicalPairs(t *testing.T) {
	layoutFixture(t)
	t.Setenv("RESOURCE_DIR", "owned path with spaces/resources")
	var out, errout bytes.Buffer
	if n := run([]string{"storage", "layout", "--check", "--archive-sources", "--backup-output", "backups/whole site"}, &out, &errout); n != 0 {
		t.Fatal(n, errout.String())
	}
	parts := strings.Split(out.String(), "\x00")
	if len(parts) != 23 {
		t.Fatal("wrong pair count", len(parts))
	}
	seen := map[string]string{}
	for i := 0; i+1 < len(parts); i += 2 {
		if !filepath.IsAbs(parts[i]) {
			t.Fatal("source is not absolute")
		}
		seen[parts[i+1]] = parts[i]
	}
	if !strings.Contains(seen["data/config/branding"], "owned path with spaces") || !strings.HasSuffix(seen["data/config"], "data/config") {
		t.Fatal("lost source provenance")
	}
}
func TestStorageLayoutRejectsUnsafeOutputsBeforeAnyDirectoryWrite(t *testing.T) {
	layoutFixture(t)
	var out, errout bytes.Buffer
	if n := run([]string{"storage", "layout", "--check", "--backup-output", "data/personal-space/new"}, &out, &errout); n != 1 {
		t.Fatal("unsafe output accepted", n)
	}
	if out.Len() != 0 || !strings.Contains(errout.String(), "storage_layout.backup_overlaps_source:") {
		t.Fatal("missing fixed refusal code")
	}
	if _, e := os.Stat("data"); !os.IsNotExist(e) {
		t.Fatal("unsafe request created path")
	}
	for _, args := range [][]string{{"--archive-sources"}, {"--backup-output", "owned"}, {"--unknown"}} {
		out.Reset()
		errout.Reset()
		if n := run(append([]string{"storage", "layout"}, args...), &out, &errout); n != 2 {
			t.Fatal("invalid layout arguments accepted", n)
		}
	}
}

func TestRecoveryCommandsRefuseMisalignedRootsBeforeArchiveOrDatabaseAccess(t *testing.T) {
	layoutFixture(t)
	for _, command := range []string{"recovery", "database-backup"} {
		var out, errout bytes.Buffer
		action := "restore"
		if command == "recovery" {
			action = "apply"
		}
		code := run([]string{command, action, "--archive", "nonexistent-owned-fixture", "--database", "owned", "--data-root", "wrong-target", "--confirm-offline"}, &out, &errout)
		if code != 1 || !strings.Contains(errout.String(), "storage_layout.recovery_root_mismatch") {
			t.Fatal("misaligned root reached recovery", command, code, errout.String())
		}
	}
	for _, path := range []string{"wrong-target", "data"} {
		if _, e := os.Stat(path); !os.IsNotExist(e) {
			t.Fatal("restore refusal created path", path)
		}
	}
	t.Setenv("RESOURCE_DIR", "custom/resources")
	var out, errout bytes.Buffer
	if code := run([]string{"recovery", "apply", "--archive", "nonexistent-owned-fixture", "--database", "owned", "--data-root", "data", "--confirm-offline"}, &out, &errout); code != 1 || !strings.Contains(errout.String(), "restore_requires_path_alignment") {
		t.Fatal("custom source silently restored into canonical target", code, errout.String())
	}
}
