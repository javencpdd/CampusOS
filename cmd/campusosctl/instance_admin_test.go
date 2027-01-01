package main

import (
	"bytes"
	"crypto/rand"
	"strings"
	"sync"
	"testing"

	"github.com/campusos/CampusOS/internal/domains/identity"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestFirstPasswordRejectsAmbiguousInput(t *testing.T) {
	for _, in := range []string{"", "\n", "first\nsecond", "abc\x00def", strings.Repeat("x", 73), strings.Repeat("x", 1000)} {
		if _, err := firstPassword(strings.NewReader(in), new(bytes.Buffer), true); err == nil {
			t.Error("accepted invalid password input")
		}
	}
	password := rand.Text()
	var out bytes.Buffer
	if runInstanceAdmin([]string{"--login", "owner", "--name", "owner", "--password", password}, strings.NewReader(""), &out, &out) != 2 || strings.Contains(out.String(), password) {
		t.Fatal("accepted or printed a password argument")
	}
}

func TestInitializeFirstAdminOnce(t *testing.T) {
	cfg, pool := fixtures.Instance(t)
	t.Setenv("CAMPUSOS_DATABASE_URL", cfg.DatabaseURL)
	args := []string{"--login", "owner", "--name", "校园管理员", "--password-stdin"}
	password := rand.Text()
	type result struct {
		code int
		out  string
	}
	run := func(secret string) result {
		var log bytes.Buffer
		code := runInstanceAdmin(args, strings.NewReader(secret+"\r\n"), &log, &log)
		return result{code, log.String()}
	}
	if _, err := pool.Exec(t.Context(), "ALTER TABLE audit.entries ADD CONSTRAINT no_bootstrap CHECK(false) NOT VALID"); err != nil {
		t.Fatal(err)
	}
	if r := run(password); r.code == 0 || strings.Contains(r.out, password) {
		t.Fatal("audit failure was not atomic")
	}
	if _, err := pool.Exec(t.Context(), "ALTER TABLE audit.entries DROP CONSTRAINT no_bootstrap"); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	results := make(chan result, 2)
	for range 2 {
		group.Go(func() { results <- run(password) })
	}
	group.Wait()
	close(results)
	var success int
	for r := range results {
		if strings.Contains(r.out, password) {
			t.Fatal("credential in command output")
		}
		if r.code == 0 {
			success++
		} else if !strings.Contains(r.out, "already exists") {
			t.Fatalf("unexpected failure: %s", r.out)
		}
	}
	if success != 1 {
		t.Fatalf("initialization succeeded %d times", success)
	}
	other := rand.Text()
	if r := run(other); r.code == 0 || strings.Contains(r.out, other) {
		t.Fatal("reinitialized")
	}
	users := identity.New(db.New(pool))
	session, err := users.SignIn(t.Context(), api.Admin, "owner", password)
	if err != nil || users.RequireOwner(t.Context(), session.Account.Actor) != nil {
		t.Fatal("owner cannot sign in")
	}
	var accounts, grants, entries int
	err = pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM identity.accounts),(SELECT count(*) FROM identity.role_bindings),
 (SELECT count(*) FROM audit.entries WHERE actor_kind='system' AND actor_id IS NULL AND action='identity.bootstrapAdmin')`).Scan(&accounts, &grants, &entries)
	if err != nil || accounts != 1 || grants != 1 || entries != 1 {
		t.Fatalf("setup counts=%d/%d/%d %v", accounts, grants, entries, err)
	}
}
