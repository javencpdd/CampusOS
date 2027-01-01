// Package reviewhints coordinates optional, read-only hints. The review
// domain remains authoritative for queue contents and reviewer access.
package reviewhints

import (
	"context"
	"crypto/cipher"
	"errors"
	"time"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
	extensions "github.com/campusos/CampusOS/internal/extensions/api"
)

type Reviews interface {
	Queue(context.Context, identity.Actor, api.Selection) (api.Page, error)
}
type Host interface {
	Binding(context.Context, identity.Actor, uuid.UUID) (extensions.Binding, error)
	Evaluate(context.Context, identity.Actor, extensions.Binding, []extensions.Row) ([]extensions.Match, error)
	Finish(context.Context, identity.Actor, extensions.Binding, string) error
}
type Service struct {
	queue Reviews
	host  Host
	key   cipher.AEAD
	now   func() time.Time
}

func New(q Reviews, h Host) (*Service, error) {
	key, err := newSealer()
	if err != nil {
		return nil, err
	}
	return &Service{q, h, key, time.Now}, nil
}

func (s *Service) AdminQueue(ctx context.Context, a identity.Actor, q api.Selection) (api.AdminPage, error) {
	if !a.Is(identity.Admin) {
		return api.AdminPage{}, identity.ErrForbidden
	}
	p, err := s.queue.Queue(ctx, a, q)
	if err != nil {
		return api.AdminPage{}, err
	}
	out := api.AdminPage{Page: p}
	if len(p.Items) == 0 {
		return out, nil
	}
	optional, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
	defer cancel()
	b, err := s.host.Binding(optional, a, p.Items[0].BoardID)
	if err == nil {
		out.HintRef = s.seal(a, reference{q, b, snapshot(p), s.now().Add(2 * time.Minute)})
	}
	return out, nil
}
func minimal(p api.Page, now time.Time) []extensions.Row {
	rows := make([]extensions.Row, len(p.Items))
	for n, i := range p.Items {
		count, age := "one", "under-1h"
		if i.Count >= 5 {
			count = "five-plus"
		} else if i.Count > 1 {
			count = "two-four"
		}
		elapsed := now.Sub(i.CreatedAt)
		if elapsed > 24*time.Hour {
			age = "over-24h"
		} else if elapsed >= time.Hour {
			age = "one-24h"
		}
		rows[n] = extensions.Row{Slot: n, Filter: extensions.Filter{State: string(i.State), CountBand: count, AgeBand: age}}
	}
	return rows
}

func stale(err error) error {
	if errors.Is(err, extensions.ErrHidden) || errors.Is(err, extensions.ErrConflict) {
		return api.ErrConflict
	}
	return err
}

// Hints re-reads the ordered page on both sides of evaluation. Only the
// host can map ephemeral slots back to a moderation version.
func (s *Service) Hints(parent context.Context, a identity.Actor, in api.HintRequest) (api.Hints, error) {
	ref, err := s.open(a, in.Reference)
	if err != nil {
		return api.Hints{}, err
	}
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	p, err := s.queue.Queue(ctx, a, ref.Selection)
	if err != nil {
		return api.Hints{}, err
	}
	if ref.Snapshot != snapshot(p) {
		return api.Hints{}, api.ErrConflict
	}
	reason := "failed"
	defer func() {
		if reason == "" {
			return
		}
		c, stop := context.WithTimeout(context.WithoutCancel(parent), time.Second)
		defer stop()
		_ = s.host.Finish(c, a, ref.Binding, reason)
	}()
	matches, err := s.host.Evaluate(ctx, a, ref.Binding, minimal(p, s.now()))
	if err != nil {
		reason = "grantChanged"
		return api.Hints{}, stale(err)
	}
	fresh, err := s.queue.Queue(ctx, a, ref.Selection)
	if err != nil {
		reason = "grantChanged"
		return api.Hints{}, err
	}
	if ref.Snapshot != snapshot(fresh) {
		reason = "queueChanged"
		return api.Hints{}, api.ErrConflict
	}
	out := api.Hints{Items: []api.Hint{}}
	previous := -1
	for _, m := range matches {
		if m.Slot <= previous || m.Slot >= len(fresh.Items) {
			return api.Hints{}, api.ErrConflict
		}
		out.Items = append(out.Items, api.Hint{Version: fresh.Items[m.Slot].Version, Hint: m.Hint})
		previous = m.Slot
	}
	if !s.now().Before(ref.Until) {
		reason = "expired"
		return api.Hints{}, api.ErrConflict
	}
	if err := s.host.Finish(ctx, a, ref.Binding, "completed"); err != nil {
		reason = "grantChanged"
		return api.Hints{}, stale(err)
	}
	reason = ""
	out.ValidForMs = min(30000, ref.Until.Sub(s.now()).Milliseconds())
	if out.ValidForMs <= 0 {
		return api.Hints{}, api.ErrConflict
	}
	return out, nil
}
