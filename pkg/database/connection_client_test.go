package database

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestConnectionSnapshotPreservesServiceTLSAndRuntimeOptions(t *testing.T) {
	clearPGDefaults(t)
	file := filepath.Join(t.TempDir(), "service.conf")
	if err := os.WriteFile(file, []byte("[owned]\nhost=service.invalid\nport=15432\nuser=service-user\ndbname=service-db\npassword=service-secret\nsslmode=require\noptions=-c statement_timeout=2000\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PGSERVICEFILE", file)
	t.Setenv("PGSERVICE", "owned")
	c, err := ParseConnection("dbname='override-db' pool_max_conns=9 statement_cache_capacity=5 description_cache_capacity=7 default_query_exec_mode=simple_protocol search_path='\"tenant name\",public'")
	if err != nil {
		t.Fatal(err)
	}
	// Neither process environment nor the service file may reselect this snapshot.
	t.Setenv("PGSERVICE", "missing")
	if err := os.WriteFile(file, []byte("[owned]\nhost=wrong.invalid\ndbname=wrong-db\n"), 0600); err != nil {
		t.Fatal(err)
	}
	api, err := c.PGXDSN()
	if err != nil {
		t.Fatal(err)
	}
	client, err := c.ClientDSN()
	if err != nil {
		t.Fatal(err)
	}
	for _, dsn := range []string{api, client} {
		if strings.Contains(dsn, "service-secret") || strings.Contains(dsn, "servicefile") || strings.Contains(dsn, "service=") {
			t.Fatal("DSN leaked a secret or retained a mutable service selector")
		}
	}
	if strings.Contains(client, "capacity=") || strings.Contains(client, "pool_") || strings.Contains(client, "query_exec_mode=") {
		t.Fatal("pgx-only settings reached libpq")
	}
	for key, value := range c.ClientSettings() {
		t.Setenv(key, value)
	}
	parsed, err := pgxpool.ParseConfig(api)
	if err != nil || parsed.ConnConfig.Host != "service.invalid" || parsed.ConnConfig.Database != "override-db" || parsed.ConnConfig.Password != "service-secret" || parsed.MaxConns != 9 || parsed.ConnConfig.RuntimeParams["search_path"] != `"tenant name",public` {
		t.Fatal("API snapshot changed after environment/service mutation", err)
	}
	parsed, err = pgxpool.ParseConfig(client)
	if err != nil || parsed.ConnConfig.Host != "service.invalid" || parsed.ConnConfig.Database != "override-db" || !strings.Contains(parsed.ConnConfig.RuntimeParams["options"], "-c statement_timeout=2000") || !strings.Contains(parsed.ConnConfig.RuntimeParams["options"], `search_path="tenant\ name",public`) {
		t.Fatal("libpq lost TLS/session/target settings", err)
	}
}

func TestConnectionClientEnvironmentExcludesUnrelatedSecrets(t *testing.T) {
	clearPGDefaults(t)
	t.Setenv("PLUGIN_SECRET_KEY", "unrelated-private-key")
	t.Setenv("PGHOSTADDR", "192.0.2.5")
	c, err := ParseConnection("postgres://u:private-password@localhost/owned?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range c.ClientEnvironment() {
		if strings.HasPrefix(value, "PLUGIN_") || strings.HasPrefix(value, "PGHOSTADDR=") || strings.Contains(value, "unrelated-private-key") {
			t.Fatal("child inherited unrelated state")
		}
	}
}

func TestConnectionPoolTargetMismatchDoesNotNeedNetwork(t *testing.T) {
	clearPGDefaults(t)
	c, err := ParseConnection("postgres://u:p@a.invalid/owned?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	for _, dsn := range []string{"postgres://u:p@a.invalid/other?sslmode=disable", "postgres://u:p@b.invalid/owned?sslmode=disable"} {
		pool, err := pgxpool.New(t.Context(), dsn)
		if err != nil {
			t.Fatal(err)
		}
		if c.CheckPool(pool) == nil {
			t.Fatal("different database/endpoint accepted")
		}
		pool.Close()
	}
}
