package domain

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

func TestCursorBoundToSelection(t *testing.T) {
	board := uuid.New()
	key := Selection{BoardID: board, Mine: true}
	row := api.ThreadSummary{Reference: api.Reference{ID: uuid.New()}, CreatedAt: time.Date(2026, 12, 30, 12, 30, 59, 123456000, time.FixedZone("CST", 8*3600))}
	cur := key.Cursor(row)
	q := api.ThreadQuery{BoardID: board.String(), Scope: "mine", Cursor: cur}
	out, err := Select(q)
	if err != nil || !out.Mine || out.BeforeID != row.ID || !out.Before.Equal(row.CreatedAt) || out.BoardID != board {
		t.Fatal("lost cursor position")
	}
	for _, alter := range []func(*api.ThreadQuery){
		func(q *api.ThreadQuery) { q.BoardID = uuid.NewString() },
		func(q *api.ThreadQuery) { q.Scope = "members" },
		func(q *api.ThreadQuery) { q.Cursor += "\n" },
		func(q *api.ThreadQuery) { q.Cursor = strings.Repeat("A", 55) },
		func(q *api.ThreadQuery) {
			q.Cursor = key.Cursor(api.ThreadSummary{Reference: row.Reference, CreatedAt: time.Date(12000, 1, 1, 0, 0, 0, 0, time.UTC)})
		},
	} {
		changed := q
		alter(&changed)
		if _, err := Select(changed); err != api.ErrInvalid {
			t.Fatal("invalid cursor allowed")
		}
	}
}

func TestKindSelectionCursor(t *testing.T) {
	row := api.ThreadSummary{Reference: api.Reference{ID: uuid.New()}, CreatedAt: time.Now().UTC()}
	kinds := []string{"", api.Post, api.Article, api.MutualAid, api.Secondhand}
	for _, kind := range kinds {
		token := (Selection{Kind: kind}).Cursor(row)
		for _, read := range kinds {
			_, err := Select(api.ThreadQuery{Kind: read, Cursor: token})
			if (err == nil) != (read == kind) {
				t.Fatal(kind, read, err)
			}
		}
	}
}
