package usecase

import (
	"context"
	"slices"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/academics/api"
	"github.com/campusos/CampusOS/internal/domains/academics/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/commands"
)

func (s Service) Read(ctx context.Context, a identity.Actor, id uuid.UUID, q api.WeekQuery) (api.Timetable, error) {
	var out api.Timetable
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.user(ctx, a); err != nil {
			return err
		}
		term, err := s.Store.Term(ctx, id, false)
		if err != nil {
			return err
		}
		today := s.today()
		cal := domain.New(term.Rules)
		week, err := cal.Week(q.Week, today)
		if err != nil {
			return err
		}
		ref, err := s.Store.Timetable(ctx, a.ID, id, false)
		if err != nil {
			return err
		}
		entries, err := s.Store.Entries(ctx, ref.ID)
		if err != nil {
			return err
		}
		out = api.Timetable{Term: term, Revision: ref.Revision, Today: today, Week: week, Days: cal.Days(week, entries), Entries: entries}
		return nil
	})
	if err != nil {
		return api.Timetable{}, err
	}
	return out, nil
}

type mutation struct {
	TermID, EntryID uuid.UUID
	Change          api.Change
	Detail          *api.Detail
}

func (s Service) Save(ctx context.Context, a identity.Actor, term, entry uuid.UUID, in api.Save) (api.Reference, error) {
	d, err := domain.NormalizeEntry(in.Detail)
	if err != nil {
		return api.Reference{}, err
	}
	operation := "addEntry"
	if entry != uuid.Nil {
		operation = "updateEntry"
	}
	return s.change(ctx, a, operation, mutation{term, entry, in.Change, &d})
}
func (s Service) Remove(ctx context.Context, a identity.Actor, term, entry uuid.UUID, in api.Change) (api.Reference, error) {
	if entry == uuid.Nil {
		return api.Reference{}, api.ErrInvalid
	}
	return s.change(ctx, a, "removeEntry", mutation{term, entry, in, nil})
}

func (s Service) change(ctx context.Context, a identity.Actor, operation string, m mutation) (api.Reference, error) {
	ch := m.Change
	if m.TermID == uuid.Nil || ch.CommandID == uuid.Nil || ch.ExpectedRevision < 0 || ch.TermRevision < 1 {
		return api.Reference{}, api.ErrInvalid
	}
	return result(commands.Execute(ctx, s.DB, key(a, ch.CommandID, operation), m, contract.AcademicsTimetableChanged, func(ctx context.Context) error {
		return s.user(ctx, a)
	}, func(ctx context.Context) (commands.Result, error) {
		term, err := s.Store.Term(ctx, m.TermID, false)
		if err != nil {
			return commands.Result{}, err
		}
		if term.Closed {
			return commands.Result{}, api.ErrClosed
		}
		if term.Revision != ch.TermRevision {
			return commands.Result{}, api.ErrConflict
		}
		ref, err := s.Store.Timetable(ctx, a.ID, m.TermID, true)
		if err != nil {
			return commands.Result{}, err
		}
		if ref.Revision != ch.ExpectedRevision {
			return commands.Result{}, api.ErrConflict
		}
		if m.Detail == nil {
			err = s.Store.RemoveEntry(ctx, ref.ID, m.EntryID)
		} else {
			all, e := s.Store.Entries(ctx, ref.ID)
			if e != nil {
				return commands.Result{}, e
			}
			if m.EntryID != uuid.Nil && !slices.ContainsFunc(all, func(v api.Entry) bool { return v.ID == m.EntryID }) {
				return commands.Result{}, api.ErrHidden
			}
			if err = domain.New(term.Rules).Check(m.EntryID, *m.Detail, all); err != nil {
				return commands.Result{}, err
			}
			err = s.Store.SaveEntry(ctx, ref.ID, m.EntryID, *m.Detail)
		}
		if err != nil {
			return commands.Result{}, err
		}
		if err = s.Store.Advance(ctx, ref); err != nil {
			return commands.Result{}, err
		}
		return commands.Result{ID: ref.ID, Revision: ref.Revision + 1}, nil
	}))
}
