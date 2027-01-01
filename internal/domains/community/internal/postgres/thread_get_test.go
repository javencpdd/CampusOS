package postgres_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
	"github.com/campusos/CampusOS/internal/domains/community/internal/postgres"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestQueryFiltersBeforeReturningBody(t *testing.T) {
	_, pool := fixtures.Instance(t)
	ctx := t.Context()
	database := db.New(pool)
	store := postgres.New(database)
	board, err := store.InsertBoard(ctx, "Test")
	if err != nil {
		t.Fatal(err)
	}
	author := uuid.New()
	for _, scope := range []api.Visibility{api.Owner, api.Members} {
		ref, err := store.InsertThread(ctx, author, api.NewThread{BoardID: board.ID, Title: "title", Body: "body", Visibility: scope})
		if err != nil {
			t.Fatal(err)
		}
		for _, state := range []string{"published", "withdrawn"} {
			for _, enabled := range []bool{true, false} {
				if _, err = pool.Exec(ctx, "UPDATE community.boards SET enabled=$1", enabled); err != nil {
					t.Fatal(err)
				}
				if _, err = pool.Exec(ctx, "UPDATE community.threads SET status=$1 WHERE id=$2", state, ref.ID); err != nil {
					t.Fatal(err)
				}
				access := domain.Access{AuthorID: author, Status: state, BoardEnabled: enabled, Visibility: scope}
				for _, id := range []uuid.UUID{author, uuid.New()} {
					want := access.ReadableBy(identity.Actor{Kind: identity.User, ID: id, Revision: 1})
					got, err := store.ReadThread(ctx, ref.ID, id)
					if want {
						if err != nil || got.Post.Body != "body" || got.Access != access {
							t.Fatalf("expected %+v, error=%v", access, err)
						}
					} else if !errors.Is(err, api.ErrNotFound) || !reflect.DeepEqual(got, domain.Record{}) {
						t.Fatalf("SQL returned hidden data for %+v", access)
					}
				}
			}
		}
		if _, err = pool.Exec(ctx, "UPDATE community.boards SET enabled=true"); err != nil {
			t.Fatal(err)
		}
	}
}
