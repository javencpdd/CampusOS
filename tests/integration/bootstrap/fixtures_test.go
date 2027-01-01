package bootstrap_test

import (
	"context"
	"errors"
	"testing"

	"github.com/campusos/CampusOS/internal/domains/community"
	posts "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/identity"
	accounts "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestSeedOnlyViaOwnersAndPreserveOnReinit(t *testing.T) {
	_, pool := fixtures.Instance(t)
	database := db.New(pool)
	ctx := t.Context()
	c, err := fixtures.Seed(ctx, database)
	if err != nil {
		t.Fatal(err)
	}
	if c.Author.Account.ID == c.Admin.Account.ID || c.Shared.ID == c.Private.ID || c.Private.Revision != 1 {
		t.Fatal("incorrect test identities or versions")
	}
	if _, err := fixtures.Seed(ctx, database); !errors.Is(err, accounts.ErrConflict) {
		t.Fatalf("duplicate account %v", err)
	}
	if _, err := community.New(database, identity.New(database)).CreateThread(ctx, c.Admin.Account.Actor, posts.NewThread{}); !errors.Is(err, accounts.ErrForbidden) {
		t.Fatalf("admin published user thread: %v", err)
	}
	if _, err := bootstrap.Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var users, threads int
	if err := pool.QueryRow(ctx, "SELECT (SELECT count(*) FROM identity.accounts),(SELECT count(*) FROM community.threads)").Scan(&users, &threads); err != nil || users != 3 || threads != 2 {
		t.Fatalf("users=%d threads=%d error=%v", users, threads, err)
	}
}

func TestNestedRollbackDoesNotLeakWrites(t *testing.T) {
	_, pool := fixtures.Instance(t)
	database := db.New(pool)
	insert := func(ctx context.Context, name string) error {
		_, err := database.SQL(ctx).Exec(ctx, "INSERT INTO community.boards(name) VALUES ($1)", name)
		return err
	}
	ctx := t.Context()
	failure := errors.New("stop")
	err := database.Within(ctx, func(ctx context.Context) error {
		if err := insert(ctx, "first"); err != nil {
			return err
		}
		err := database.Within(ctx, func(child context.Context) error {
			if err := insert(child, "second"); err != nil {
				return err
			}
			return failure
		})
		if err != failure {
			return errors.New("nested error lost")
		}
		if err := insert(ctx, "second"); err != nil {
			return err
		}
		return failure
	})
	if err != failure {
		t.Fatal(err)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM community.boards").Scan(&count); err != nil || count != 0 {
		t.Fatalf("rollback %d %v", count, err)
	}
}
