// Package fixtures provisions data only for explicitly isolated test runs.
// The application must never import this package.
package fixtures

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/platform/config"
)

// Database creates a disposable child database for one test in the temporary
// cluster owned by scripts/with-test-postgres.sh. Never accept the runtime URL.
func Database(t testing.TB) config.Config {
	t.Helper()
	raw := os.Getenv("CAMPUSOS_TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("requires scripts/with-test-postgres.sh")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "postgres" || u.Hostname() != "127.0.0.1" || u.Port() == "" ||
		!strings.HasPrefix(u.Path, "/campusos_test_") || u.RawQuery != "sslmode=disable" {
		t.Fatal("expected a disposable local PostgreSQL test cluster")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	admin, err := pgx.Connect(ctx, raw)
	if err != nil {
		t.Fatalf("test cluster unavailable: %v", err)
	}
	t.Cleanup(func() { admin.Close(context.Background()) })
	var connected string
	if err = admin.QueryRow(ctx, "SELECT current_database()").Scan(&connected); err != nil || connected != u.Path[1:] {
		t.Fatal("test cluster identity mismatch")
	}
	var b [10]byte
	if _, err = rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	name := "case_" + hex.EncodeToString(b[:])
	ident := pgx.Identifier{name}.Sanitize()
	if _, err = admin.Exec(ctx, "CREATE DATABASE "+ident+" TEMPLATE template0"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "DROP DATABASE "+ident+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
	})
	u.Path = "/" + name
	return config.Config{DataDir: t.TempDir(), HTTPAddr: "127.0.0.1:0", DatabaseURL: u.String(), MaxConnections: 8,
		StartTimeout: 5 * time.Second, ShutdownTimeout: 3 * time.Second, ProbeTimeout: time.Second}
}
