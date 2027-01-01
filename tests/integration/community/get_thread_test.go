package community_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community"
	posts "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/identity"
	accounts "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestGetThreadUsesCurrentSessionAndVisibility(t *testing.T) {
	_, pool := fixtures.Instance(t)
	ctx := t.Context()
	database := db.New(pool)
	c, err := fixtures.Seed(ctx, database)
	if err != nil {
		t.Fatal(err)
	}
	users := identity.New(database)
	forum := community.New(database, users)
	login := func(p fixtures.Person) accounts.Session {
		t.Helper()
		s, err := users.SignIn(ctx, p.Account.Kind, p.Login, p.Password)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	author, reader, admin := login(c.Author), login(c.Reader), login(c.Admin)
	check := func(actor accounts.Actor, id uuid.UUID, want error) {
		t.Helper()
		got, err := forum.Get(ctx, actor, id)
		if !errors.Is(err, want) {
			t.Fatalf("got %v want %v", err, want)
		}
		if want != nil {
			if !reflect.DeepEqual(got, posts.Thread{}) {
				t.Fatal("sensitive fields returned on rejection")
			}
			return
		}
		if got.ID != id || got.Body == "" || got.Revision != 1 || got.Board != c.Board || got.Mine != (actor.ID == author.Account.ID) {
			t.Fatal("incorrect reader projection")
		}
	}
	check(accounts.Actor{}, c.Shared.ID, accounts.ErrUnauthenticated)
	check(admin.Account.Actor, c.Shared.ID, accounts.ErrForbidden)
	check(author.Account.Actor, c.Shared.ID, nil)
	check(author.Account.Actor, c.Private.ID, nil)
	check(reader.Account.Actor, c.Shared.ID, nil)
	check(reader.Account.Actor, c.Private.ID, posts.ErrNotFound)
	check(reader.Account.Actor, uuid.New(), posts.ErrNotFound)
	check(reader.Account.Actor, uuid.Nil, posts.ErrNotFound)
	if _, err = pool.Exec(ctx, "UPDATE identity.accounts SET enabled=false WHERE id=$1", reader.Account.ID); err != nil {
		t.Fatal(err)
	}
	check(reader.Account.Actor, c.Shared.ID, accounts.ErrUnauthenticated)
	if _, err = pool.Exec(ctx, "UPDATE community.threads SET status='withdrawn', revision=revision+1 WHERE id=$1", c.Shared.ID); err != nil {
		t.Fatal(err)
	}
	check(author.Account.Actor, c.Shared.ID, posts.ErrNotFound)
	if _, err = pool.Exec(ctx, "UPDATE community.boards SET enabled=false WHERE id=$1", c.Board.ID); err != nil {
		t.Fatal(err)
	}
	check(author.Account.Actor, c.Private.ID, posts.ErrNotFound)
	if err = users.SignOut(ctx, accounts.User, author.Token); err != nil {
		t.Fatal(err)
	}
	check(author.Account.Actor, c.Private.ID, accounts.ErrUnauthenticated)
}
