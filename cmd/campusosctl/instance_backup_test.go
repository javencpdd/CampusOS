package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestSnapshotCLIIndependentVerification(t *testing.T) {
	cfg, pool := fixtures.Instance(t)
	pool.Close()
	dir := filepath.Join(t.TempDir(), "snapshot")
	t.Setenv("CAMPUSOS_DATABASE_URL", cfg.DatabaseURL)
	t.Setenv("CAMPUSOS_DATA_DIR", "")
	invoke := func(want int, args ...string) string {
		t.Helper()
		var out, errout bytes.Buffer
		code := runInstance(args, &out, &errout)
		if code != want || (code == 0) != (errout.Len() == 0) || strings.Contains(errout.String(), "private-value") || strings.Contains(errout.String(), cfg.DatabaseURL) {
			t.Fatalf("code=%d", code)
		}
		return out.String()
	}
	invoke(2, "backup")
	invoke(2, "verify", "--snapshot", dir)
	invoke(2, "backup", "--private-value")
	body := invoke(0, "backup", "--output", dir)
	var result struct {
		Checksum string `json:"sha256"`
	}
	if json.Unmarshal([]byte(body), &result) != nil || len(result.Checksum) != 64 {
		t.Fatal("missing manifest checksum")
	}
	invoke(1, "backup", "--output", dir)
	t.Setenv("CAMPUSOS_DATABASE_URL", "private-value")
	if got := invoke(0, "verify", "--snapshot", dir, "--sha256", result.Checksum); got != body {
		t.Fatal("verification changed its inventory")
	}
	invoke(1, "verify", "--snapshot", dir, "--sha256", "private-value")
	if err := os.WriteFile(filepath.Join(dir, "extra"), []byte("private-value"), 0600); err != nil {
		t.Fatal(err)
	}
	invoke(1, "verify", "--snapshot", dir, "--sha256", result.Checksum)
}
