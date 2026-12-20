package config

import (
	"errors"
	"os"
	"testing"

	"github.com/campusos/CampusOS/pkg/database"
)

func isolateDatabaseDeploymentEnvironment(t *testing.T) {
	t.Helper()
	for _, key := range []string{"DATABASE_DSN", "DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD", "POSTGRES_PORT", "POSTGRES_PASSWORD", "CAMPUSOS_MANAGED_ENV_FILE", "CAMPUSOS_SKIP_DOTENV"} {
		t.Setenv(key, "")
	}
}

func TestDatabaseDeploymentFieldsHaveOneSourceAndConflictGuard(t *testing.T) {
	t.Chdir(t.TempDir())
	isolateDatabaseDeploymentEnvironment(t)
	if e := os.WriteFile(".env", []byte("DB_HOST=db.invalid\nDB_PORT=15432\nDB_NAME=owned\nDB_USER=fixture\nDB_PASSWORD='owned value'\n"), 0600); e != nil {
		t.Fatal(e)
	}
	cfg := Load()
	c, err := database.ParseConnection(cfg.Database.DSN)
	if cfg.Database.ConnectionError != nil || err != nil || c.Host != "db.invalid" || c.Database != "owned" || c.Password != "owned value" {
		t.Fatal("legacy values ignored", cfg.Database.ConnectionError, err)
	}
	t.Setenv("DB_NAME", "process-owned")
	if c, e := database.ParseConnection(Load().Database.DSN); e != nil || c.Database != "process-owned" {
		t.Fatal("process precedence changed", e)
	}
	t.Setenv("DATABASE_DSN", "postgres://fixture:owned%20value@db.invalid:15432/another?sslmode=disable")
	cfg = Load()
	if !errors.Is(cfg.Database.ConnectionError, database.ErrConnectionConflict) {
		t.Fatal("divergent database fields accepted", cfg.Database.ConnectionError)
	}
	if _, e := database.ParseConnection(cfg.Database.DSN); e == nil {
		t.Fatal("conflict left a connectable default DSN")
	}
}

func TestDeploymentSnapshotIsLiteralAndStable(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_HOST", "process-host")
	if e := os.WriteFile(".env", []byte("DB_NAME=file-db\nDB_HOST=file-host\nprintf unsafe > marker\n"), 0600); e != nil {
		t.Fatal(e)
	}
	source := ReadDeploymentEnvironment(false)
	t.Setenv("DB_HOST", "changed-host")
	if source.Value("DB_HOST", "") != "process-host" || source.Value("DB_NAME", "") != "file-db" {
		t.Fatal("deployment snapshot changed")
	}
	if _, e := os.Stat("marker"); !os.IsNotExist(e) {
		t.Fatal("dotenv executed shell text")
	}
	if ReadDeploymentEnvironment(true).Value("DB_NAME", "fallback") != "fallback" {
		t.Fatal("explicit dotenv skip ignored")
	}
	for key := range source.ApplicationValues() {
		if key == "PATH" || key == "HOME" {
			t.Fatal("application export included shell control")
		}
	}
}
