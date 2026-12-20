package database

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func connectionLookup(values map[string]string) func(string, string) string {
	return func(key, fallback string) string {
		if v := values[key]; v != "" {
			return v
		}
		return fallback
	}
}
func clearPGDefaults(t *testing.T) {
	t.Helper()
	for key := range postgresEnvironment {
		t.Setenv(key, "")
	}

}

func TestConnectionDefaultsLegacyAndExplicitDSN(t *testing.T) {
	clearPGDefaults(t)
	for _, test := range []struct {
		name                     string
		values                   map[string]string
		host, db, user, password string
		port                     uint16
	}{
		{"default", nil, "localhost", "campusos", "campusos", "campusos_dev", 5432},
		{"legacy", map[string]string{"DB_HOST": "127.0.0.1", "DB_PORT": "15432", "DB_NAME": "owned data", "DB_USER": "owned+user", "DB_PASSWORD": "p a'ss\\word@"}, "127.0.0.1", "owned data", "owned+user", "p a'ss\\word@", 15432},
		{"aliases", map[string]string{"POSTGRES_PORT": "25432", "POSTGRES_PASSWORD": "alias secret"}, "localhost", "campusos", "campusos", "alias secret", 25432},
		{"ipv6", map[string]string{"DB_HOST": "::1", "DB_NAME": "owned/db"}, "::1", "owned/db", "campusos", "campusos_dev", 5432},
		{"socket", map[string]string{"DB_HOST": "/tmp/owned socket"}, "/tmp/owned socket", "campusos", "campusos", "campusos_dev", 5432},
		{"dsn", map[string]string{"DATABASE_DSN": "postgres://own:secret@db.invalid:25432/owned?sslmode=disable"}, "db.invalid", "owned", "own", "secret", 25432},
	} {
		t.Run(test.name, func(t *testing.T) {
			c, err := ResolveConnection(connectionLookup(test.values))
			if err != nil || c.Host != test.host || c.Database != test.db || c.User != test.user || c.Password != test.password || c.Port != test.port {
				t.Fatal("wrong resolved connection", err, c.Host, c.Database, c.User, c.Port)
			}
		})
	}
}

func TestConflictingConnectionFailsWithoutDisclosingValues(t *testing.T) {
	clearPGDefaults(t)
	base := "postgres://owned:private-fixture-value@db-a.invalid:15432/app_a?sslmode=disable"
	for _, key := range []string{"DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD"} {
		t.Run(key, func(t *testing.T) {
			value := "different-private-value"
			if key == "DB_PORT" {
				value = "25432"
			}
			_, err := ResolveConnection(connectionLookup(map[string]string{"DATABASE_DSN": base, key: value}))
			if !errors.Is(err, ErrConnectionConflict) || !strings.Contains(err.Error(), key) || strings.Contains(err.Error(), "private-fixture") || strings.Contains(err.Error(), value) {
				t.Fatal("conflict accepted or leaked values", err)
			}
		})
	}
	_, err := ResolveConnection(connectionLookup(map[string]string{"DATABASE_DSN": base, "DB_HOST": "DB-A.INVALID", "DB_PORT": "15432", "DB_NAME": "app_a", "DB_USER": "owned", "DB_PASSWORD": "private-fixture-value", "POSTGRES_PORT": "55432"}))
	if err != nil {
		t.Fatal("matching fields or explicit DB_PORT precedence rejected", err)
	}
	for _, value := range []string{"bad", "0", "65536"} {
		if _, e := ResolveConnection(connectionLookup(map[string]string{"DB_PORT": value})); e == nil {
			t.Fatal("invalid legacy port accepted")
		}
	}
}

func TestClientConnectionPreservesOptionsAndRemovesSecrets(t *testing.T) {
	clearPGDefaults(t)
	cases := []string{
		"postgres://u:p%20a%27ss%5Cword%40@localhost:15432/owned?sslmode=verify-full&application_name=owned&search_path=tenant&pool_max_conns=7",
		"postgres://u:p%20a%27ss%5Cword%40@localhost:15432/other?database=owned&sslmode=verify-full&application_name=owned&search_path=tenant&pool_max_conns=7",
		"host=localhost port=15432 user='u' password='p a\\'ss\\\\word@' dbname=owned sslmode=verify-full application_name=owned search_path=tenant pool_max_conns=7",
	}
	for _, dsn := range cases {
		c, err := ParseConnection(dsn)
		if err != nil {
			t.Fatal(err)
		}
		safe, err := c.ClientDSN()
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(safe, "password") || strings.Contains(safe, "pool_max") || strings.Contains(safe, "ss\\") || strings.Contains(safe, "database=") {
			t.Fatal("client DSN retained credentials, redundant alias or pgx-only parameters")
		}
		// Reparse with the separately supplied password, as the libpq environment does.
		t.Setenv("PGPASSWORD", c.Password)
		parsed, err := pgxpool.ParseConfig(safe)
		if err != nil || parsed.ConnConfig.Host != c.Host || parsed.ConnConfig.Database != c.Database || parsed.ConnConfig.User != c.User || parsed.ConnConfig.Password != c.Password || !strings.Contains(parsed.ConnConfig.RuntimeParams["options"], "-c search_path=tenant") || parsed.ConnConfig.RuntimeParams["application_name"] != "owned" {
			t.Fatal("client connection changed target/options", err)
		}
		if !strings.Contains(safe, "sslmode='verify-full'") {
			t.Fatal("SSL mode dropped")
		}
		api, err := c.PGXDSN()
		if err != nil {
			t.Fatal(err)
		}
		ap, err := pgxpool.ParseConfig(api)
		if err != nil || ap.MaxConns != 7 || ap.ConnConfig.RuntimeParams["search_path"] != "tenant" {
			t.Fatal("API connection lost runtime/pool options", err)
		}

	}
	if _, err := ParseConnection("password='must-not-leak"); err == nil || strings.Contains(err.Error(), "must-not-leak") {
		t.Fatal("invalid DSN accepted or leaked")
	}
}
