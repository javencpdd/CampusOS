package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func databaseEnvironmentFixture(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, key := range []string{"DATABASE_DSN", "DB_HOST", "DB_PORT", "DB_USER", "DB_NAME", "DB_PASSWORD", "POSTGRES_PASSWORD", "POSTGRES_PORT", "PGHOST", "PGUSER", "PGPORT", "PGDATABASE", "PGPASSWORD", "PGSERVICE", "PGSERVICEFILE", "CAMPUSOS_MANAGED_ENV_FILE"} {
		t.Setenv(key, "")
	}
	t.Setenv("CAMPUSOS_DATABASE_PROFILE", "postgresql")
	t.Setenv("CAMPUSOS_SKIP_DOTENV", "false")
	t.Setenv("PSQL_MODE", "host")
	bin := t.TempDir()
	tool := filepath.Join(bin, "psql")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestDatabaseEnvironmentRejectsConflictBeforeToolsOrOutput(t *testing.T) {
	databaseEnvironmentFixture(t)
	t.Setenv("DATABASE_DSN", "postgres://u:private-only@a.invalid/a?sslmode=disable")
	t.Setenv("DB_NAME", "b")
	file := filepath.Join(t.TempDir(), "environment")
	var out, errout bytes.Buffer
	code := run([]string{"database", "environment", "--file", file}, &out, &errout)
	if code != 1 || !strings.Contains(errout.String(), "database.connection_conflict") || strings.Contains(errout.String(), "private-only") || out.Len() != 0 {
		t.Fatal(code, out.String(), errout.String())
	}
	if _, e := os.Stat(file); !os.IsNotExist(e) {
		t.Fatal("conflict wrote environment file")
	}
}

func TestDatabaseEnvironmentKeepsCredentialPrivateAndPinsResolvedValues(t *testing.T) {
	databaseEnvironmentFixture(t)
	if err := os.WriteFile(".env", []byte("DB_HOST=file.invalid\nDB_PORT=15432\nDB_NAME=owned db\nDB_USER=owned-user\nDB_PASSWORD='p a$ss@\\word'\nprintf executed > marker\n"), 0600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "environment")
	var out, errout bytes.Buffer
	if code := run([]string{"database", "environment", "--file", file}, &out, &errout); code != 0 {
		t.Fatal(code, errout.String())
	}
	if out.Len() != 0 || errout.Len() != 0 {
		t.Fatal("environment wrote public output")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	chunks := bytes.Split(raw, []byte{0})
	values := map[string]string{}
	for i := 0; i+1 < len(chunks); i += 2 {
		values[string(chunks[i])] = string(chunks[i+1])
	}
	if values["DB_NAME"] != "owned db" || values["PGPASSWORD"] != "p a$ss@\\word" || strings.Contains(values["CAMPUSOS_PG_CLIENT_DSN"], "p a") || values["CAMPUSOS_SKIP_DOTENV"] != "true" {
		t.Fatal("resolved values changed or password entered client argument")
	}
	if _, e := os.Stat("marker"); !os.IsNotExist(e) {
		t.Fatal("deployment text was executed")
	}
	before := append([]byte(nil), raw...)
	if code := run([]string{"database", "environment", "--file", file}, &out, &errout); code != 1 {
		t.Fatal("existing file overwritten", code)
	}
	after, _ := os.ReadFile(file)
	if !bytes.Equal(before, after) {
		t.Fatal("existing private file modified")
	}
}

func TestDatabaseEnvironmentRequiresDeclaredTargetAndRejectsMemory(t *testing.T) {
	databaseEnvironmentFixture(t)
	file := filepath.Join(t.TempDir(), "environment")
	for _, test := range []struct{ profile, dsn, reason string }{{"postgresql", "", "database.explicit_target_required"}, {"memory", "postgres://u:p@localhost/db?sslmode=disable", "database.maintenance_requires_postgresql"}} {
		t.Setenv("CAMPUSOS_DATABASE_PROFILE", test.profile)
		t.Setenv("DATABASE_DSN", test.dsn)
		var out, errout bytes.Buffer
		if code := run([]string{"database", "environment", "--file", file}, &out, &errout); code != 1 || !strings.Contains(errout.String(), test.reason) {
			t.Fatal(code, errout.String())
		}
	}
}
