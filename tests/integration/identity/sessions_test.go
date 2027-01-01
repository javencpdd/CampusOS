package identity_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestSessionDomainsAndRevocation(t *testing.T) {
	_, pool := fixtures.Instance(t)
	database := db.New(pool)
	users := identity.New(database)
	ctx := t.Context()
	site, err := fixtures.Seed(ctx, database)
	if err != nil {
		t.Fatal(err)
	}
	a := site.Author
	for _, tc := range []struct {
		kind            api.Kind
		login, password string
	}{
		{api.User, "unregistered", a.Password},
		{api.User, a.Login, site.Admin.Password},
		{api.Admin, a.Login, a.Password},
		{api.User, a.Login, "incorrect"},
	} {
		if _, err := users.SignIn(ctx, tc.kind, tc.login, tc.password); !errors.Is(err, api.ErrUnauthenticated) {
			t.Fatalf("unexpected sign-in response %v", err)
		}
	}
	session, err := users.SignIn(ctx, api.User, "  AUTHOR  ", a.Password)
	if err != nil || session.Account.ID != a.Account.ID || session.Account.SessionID == uuid.Nil {
		t.Fatalf("sign in: %v", err)
	}
	raw, err := json.Marshal(session)
	if err != nil || strings.Contains(string(raw), session.Token) || strings.Contains(string(raw), session.Account.SessionID.String()) {
		t.Fatal("session leaked in DTO")
	}
	var digest []byte
	if err := pool.QueryRow(ctx, "SELECT digest FROM identity.sessions WHERE id=$1", session.Account.SessionID).Scan(&digest); err != nil || len(digest) != 32 || strings.Contains(string(digest), session.Token) {
		t.Fatalf("stored digest: %v", err)
	}
	if _, err := users.Resolve(ctx, api.Admin, session.Token); !errors.Is(err, api.ErrUnauthenticated) {
		t.Fatal("wrong audience accepted")
	}
	if err := users.SignOut(ctx, api.Admin, session.Token); err != nil {
		t.Fatal(err)
	}
	resolved, err := users.Resolve(ctx, api.User, session.Token)
	if err != nil || resolved.Token != "" || resolved.Account != session.Account {
		t.Fatalf("resolve: %v", err)
	}
	if err := users.CheckSession(ctx, resolved.Account.Actor); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := users.SignOut(ctx, api.User, session.Token); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := users.Resolve(ctx, api.User, session.Token); !errors.Is(err, api.ErrUnauthenticated) {
		t.Fatal("revoked session resolved")
	}
	if err := users.CheckSession(ctx, resolved.Account.Actor); !errors.Is(err, api.ErrUnauthenticated) {
		t.Fatal("stale actor still active")
	}
}

func TestExpiredAndChangedAccountSessions(t *testing.T) {
	_, pool := fixtures.Instance(t)
	ctx := t.Context()
	database := db.New(pool)
	site, err := fixtures.Seed(ctx, database)
	if err != nil {
		t.Fatal(err)
	}
	users := identity.New(database)
	a := site.Reader
	for _, statement := range []string{
		"UPDATE identity.sessions SET issued_at=now()-interval '2 days',expires_at=now()-interval '1 day' WHERE account_id=$1",
		"UPDATE identity.accounts SET revision=revision+1 WHERE id=$1",
		"UPDATE identity.accounts SET enabled=false WHERE id=$1",
	} {
		session, err := users.SignIn(ctx, api.User, a.Login, a.Password)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = pool.Exec(ctx, statement, a.Account.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := users.Resolve(ctx, api.User, session.Token); !errors.Is(err, api.ErrUnauthenticated) {
			t.Fatalf("resolved stale session after %s", statement)
		}
		if err := users.CheckSession(ctx, session.Account.Actor); !errors.Is(err, api.ErrUnauthenticated) {
			t.Fatal("stale authority accepted")
		}
	}
	if _, err := users.SignIn(ctx, api.User, a.Login, a.Password); !errors.Is(err, api.ErrUnauthenticated) {
		t.Fatal("disabled account accepted")
	}
}
