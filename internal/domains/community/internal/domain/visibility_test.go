package domain

import (
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

func TestVisibility(t *testing.T) {
	owner := uuid.New()
	for _, kind := range []identity.Kind{identity.User, identity.Admin, ""} {
		for _, id := range []uuid.UUID{owner, uuid.New(), uuid.Nil} {
			for _, scope := range []api.Visibility{api.Members, api.Owner, "future"} {
				for _, state := range []string{"published", "withdrawn", "future"} {
					for _, enabled := range []bool{true, false} {
						f := Access{AuthorID: owner, Visibility: scope, Status: state, BoardEnabled: enabled}
						a := identity.Actor{Kind: kind, Revision: 1, ID: id}
						want := a.Kind == identity.User && id != uuid.Nil && enabled && state == "published" &&
							(scope == api.Members || scope == api.Owner && owner == id)
						if f.ReadableBy(a) != want {
							t.Errorf("kind %s id %s facts %+v", kind, id, f)
						}
					}
				}
			}
		}
	}
}
