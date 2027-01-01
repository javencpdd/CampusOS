package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
)

func TestReviewStateMatrix(t *testing.T) {
	admin := identity.Actor{Kind: identity.Admin, ID: uuid.New(), Revision: 1}
	mod := identity.Actor{Kind: identity.User, ID: uuid.New(), Revision: 1}
	c := api.Record{Version: api.Version{ID: uuid.New(), Revision: 4}, Subject: api.Subject{Target: api.Target{Revision: 5}, AuthorID: uuid.New()}}
	for _, test := range []struct {
		state api.State
		who   identity.Actor
		want  []string
	}{
		{api.Pending, mod, []string{"escalate", "dismiss"}}, {api.Pending, admin, []string{"withdraw", "dismiss"}},
		{api.Escalated, mod, nil}, {api.Escalated, admin, []string{"withdraw", "dismiss"}},
		{api.Withdrawn, admin, nil}, {api.Appealed, admin, []string{"restore", "uphold"}},
		{api.Upheld, admin, nil}, {api.Dismissed, mod, nil}, {api.Restored, admin, nil},
	} {
		c.State = test.state
		if got := Actions(c, test.who); !slices.Equal(got, test.want) {
			t.Fatal(test.state, got)
		}
		for _, verb := range []string{"withdraw", "dismiss", "escalate", "restore", "uphold", "appeal"} {
			in := api.Decision{ExpectedRevision: 4, TargetRevision: c.CurrentRevision(), Action: verb}
			_, err := Decide(c, test.who, in)
			if (err == nil) != slices.Contains(test.want, verb) {
				t.Fatalf("%s %s %v", test.state, verb, err)
			}
		}
	}
	c.State = api.Pending
	c.Reporter = true
	if len(Actions(c, mod)) > 0 {
		t.Fatal("reporter decided own complaint")
	}
	c.State = api.Appealed
	c.WithdrawnBy = admin.ID
	if len(Actions(c, admin)) > 0 {
		t.Fatal("original reviewer accepted appeal")
	}
	if _, err := Decide(c, admin, api.Decision{}); !errors.Is(err, api.ErrConflict) {
		t.Fatal(err)
	}
	for _, s := range []string{"  ", "\x00", strings.Repeat("字", 501)} {
		if _, err := Reason(s); !errors.Is(err, api.ErrInvalid) {
			t.Fatal(s)
		}
	}
}
