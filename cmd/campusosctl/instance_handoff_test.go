package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/campusos/CampusOS/internal/operations/restore"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestHandoffCLIRequiresAnIndependentSource(t *testing.T) {
	cfg, initial := fixtures.Instance(t)
	initial.Close()
	target := fixtures.Database(t)
	t.Setenv("CAMPUSOS_DATA_DIR", "")
	t.Setenv("CAMPUSOS_DATABASE_URL", cfg.DatabaseURL)
	invoke := func(want int, args ...string) []byte {
		t.Helper()
		var out, stderr bytes.Buffer
		code := runInstance(args, &out, &stderr)
		if code != want || (code == 0) != (stderr.Len() == 0) || strings.Contains(stderr.String(), "private-value") || strings.Contains(stderr.String(), cfg.DatabaseURL) {
			t.Fatalf("unexpected %s result %d", args[0], code)
		}
		return out.Bytes()
	}
	path := filepath.Join(t.TempDir(), "original")
	var manifest struct {
		Digest string `json:"sha256"`
	}
	if json.Unmarshal(invoke(0, "backup", "--output", path), &manifest) != nil {
		t.Fatal("missing checksum")
	}
	t.Setenv("CAMPUSOS_DATABASE_URL", target.DatabaseURL)
	common := []string{"--snapshot", path, "--sha256", manifest.Digest}
	var rec restore.Report
	if json.Unmarshal(invoke(0, append([]string{"restore"}, common...)...), &rec) != nil || rec.State != "quarantined" {
		t.Fatal("restore did not return a report")
	}
	common = append(common, "--review", rec.Review)
	review := append([]string{"review", "--epoch", rec.Epoch.String()}, common...)
	enable := append([]string{"activate", "--confirm-epoch", rec.Epoch.String()}, common...)
	t.Setenv("CAMPUSOS_HANDOFF_SOURCE_DATA_DIR", "")
	t.Setenv("CAMPUSOS_HANDOFF_SOURCE_URL", "private-value")
	invoke(1, review...)
	invoke(2, append([]string{"activate"}, review[1:]...)...)
	t.Setenv("CAMPUSOS_HANDOFF_SOURCE_URL", cfg.DatabaseURL)
	invoke(1, "status")
	invoke(1, "init")
	invoke(0, review...)
	invoke(1, "status")
	invoke(0, enable...)
	invoke(0, "status")
	t.Setenv("CAMPUSOS_DATABASE_URL", cfg.DatabaseURL)
	invoke(1, "status")
	invoke(1, "init")
}
