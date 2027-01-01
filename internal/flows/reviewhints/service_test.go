package reviewhints

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
	ext "github.com/campusos/CampusOS/internal/extensions/api"
)

type scenario struct {
	page        api.Page
	board       uuid.UUID
	unavailable bool
	changed     bool
	interrupt   func()
	seen        []ext.Row
	outcome     string
}

func (f *scenario) Queue(_ context.Context, _ identity.Actor, q api.Selection) (api.Page, error) {
	if q.BoardID != f.board.String() || q.View != "pending" || q.Cursor != "page-two" {
		return api.Page{}, api.ErrHidden
	}
	return f.page, nil
}
func (f *scenario) Binding(_ context.Context, _ identity.Actor, board uuid.UUID) (ext.Binding, error) {
	if f.unavailable {
		return ext.Binding{}, ext.ErrHidden
	}
	return ext.Binding{Board: board, Epoch: 3}, nil
}
func (f *scenario) Evaluate(_ context.Context, _ identity.Actor, _ ext.Binding, in []ext.Row) ([]ext.Match, error) {
	f.seen = in
	if f.interrupt != nil {
		f.interrupt()
	}
	return []ext.Match{{Slot: 1, Hint: "backlog"}}, nil
}
func (f *scenario) Finish(_ context.Context, _ identity.Actor, _ ext.Binding, outcome string) error {
	if f.changed && outcome == "completed" {
		return ext.ErrHidden
	}
	f.outcome = outcome
	return nil
}

func TestPageReferenceAndLateResults(t *testing.T) {
	for _, mode := range []string{"ok", "unavailable", "reorder", "revision", "new-report", "grant", "expiry", "session", "tamper"} {
		t.Run(mode, func(t *testing.T) {
			now := time.Now().UTC()
			a := identity.Actor{ID: uuid.New(), Kind: identity.Admin, Revision: 1, SessionID: uuid.New()}
			f := &scenario{board: uuid.New(), unavailable: mode == "unavailable"}
			for n, h := range []int{1, 25} {
				f.page.Items = append(f.page.Items, api.Item{Version: api.Version{ID: uuid.New(), Revision: 1}, BoardID: f.board, Count: int64(1 + 4*n), State: api.Pending, CreatedAt: now.Add(-time.Duration(h) * time.Hour), UpdatedAt: now})
			}
			s, err := New(f, f)
			if err != nil {
				t.Fatal(err)
			}
			s.now = func() time.Time { return now }
			page, err := s.AdminQueue(t.Context(), a, api.Selection{BoardID: f.board.String(), View: "pending", Cursor: "page-two"})
			if err != nil || len(page.Items) != 2 {
				t.Fatal(err)
			}
			if f.unavailable {
				if page.HintRef != "" {
					t.Fatal("issued for disabled plugin")
				}
				return
			}
			if page.HintRef == "" || strings.Contains(page.HintRef, a.SessionID.String()) {
				t.Fatal("reference")
			}
			in := api.HintRequest{Reference: page.HintRef}
			if mode == "session" {
				a.SessionID = uuid.New()
			}
			if mode == "tamper" {
				in.Reference = "x" + in.Reference
			}
			f.interrupt = func() {
				switch mode {
				case "reorder":
					f.page.Items[0], f.page.Items[1] = f.page.Items[1], f.page.Items[0]
				case "revision":
					f.page.Items[0].Revision++
				case "new-report":
					f.page.Items = append([]api.Item{{}}, f.page.Items...)
				case "grant":
					f.changed = true
				case "expiry":
					now = now.Add(2 * time.Minute)
				}
			}
			data, err := s.Hints(t.Context(), a, in)
			switch mode {
			case "ok":
				if err != nil || len(data.Items) != 1 || data.Items[0].ID != page.Items[1].ID || data.ValidForMs != 30000 || f.outcome != "completed" {
					t.Fatal(data, err)
				}
				if len(f.seen) != 2 || f.seen[0].AgeBand != "one-24h" || f.seen[1].AgeBand != "over-24h" || f.seen[1].CountBand != "five-plus" {
					t.Fatal(f.seen)
				}
			case "session", "tamper":
				if !errors.Is(err, api.ErrHidden) || f.seen != nil {
					t.Fatal("invalid reference executed", err)
				}
			default:
				if !errors.Is(err, api.ErrConflict) || len(data.Items) != 0 || f.outcome == "" || f.outcome == "completed" {
					t.Fatal("stale result", data, err, f.outcome)
				}
			}
		})
	}
}
