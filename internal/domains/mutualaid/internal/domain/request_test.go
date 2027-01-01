package domain

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

// The displayed controls and command authorization must agree for every
// combination of role and state, including both terminal states.
func TestAvailableActionsMatchTransitionRules(t *testing.T) {
	helper := identity.Actor{ID: uuid.New()}
	for _, status := range []string{Open, Working, Closed, Resolved} {
		record := Record{State: status, Revision: 1}
		if status == Working || status == Resolved {
			record.Participant = helper.ID
		}
		for _, role := range []string{"owner", "helper", "other"} {
			actor := identity.Actor{ID: uuid.New()}
			mine := role == "owner"
			if role == "helper" {
				actor = helper
			}
			actions := record.Actions(actor, mine)
			if actions == nil {
				t.Fatal("missing action list")
			}
			for _, action := range []string{"accept", "release", "close", "resolve", "other"} {
				next, err := record.Next(actor, mine, action)
				if (err == nil) != slices.Contains(actions, action) {
					t.Fatalf("%s %s %s: %v", status, role, action, err)
				}
				if err == nil {
					if next.Revision != 2 || next.Feed().Label == "" ||
						((next.State == Working || next.State == Resolved) != (next.Participant != uuid.Nil)) {
						t.Fatal(next)
					}
				}
			}
		}
	}
}
