package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/campusos/CampusOS/internal/domains/assets"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestAssetInspectionCLI(t *testing.T) {
	cfg, pool := fixtures.Instance(t)
	t.Setenv("CAMPUSOS_DATABASE_URL", cfg.DatabaseURL)
	t.Setenv("CAMPUSOS_DATA_DIR", cfg.DataDir)
	invoke := func(expected int, args ...string) string {
		t.Helper()
		var buf bytes.Buffer
		code := runInstance(append([]string{"assets"}, args...), &buf, &buf)
		if code != expected {
			t.Fatal(code, buf.String())
		}
		return buf.String()
	}
	invoke(2)
	invoke(2, "cleanup")
	invoke(1, "check")
	if _, err := os.Stat(filepath.Join(cfg.DataDir, "objects")); !os.IsNotExist(err) {
		t.Fatal("inspection created missing storage")
	}
	if _, err := assets.Connect(t.Context(), db.New(pool), cfg.DataDir); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(invoke(0, "check"), "examined=0") {
		t.Fatal("missing totals")
	}
	file := filepath.Join(cfg.DataDir, "objects", "private-file")
	if err := os.WriteFile(file, []byte("unknown"), 0600); err != nil {
		t.Fatal(err)
	}
	out := invoke(1, "check", "--record")
	if !strings.Contains(out, "untracked=1") || strings.Contains(out, "private-file") {
		t.Fatal(out)
	}
	var total int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM assets.inspections").Scan(&total); err != nil || total != 1 {
		t.Fatal(total, err)
	}
}
