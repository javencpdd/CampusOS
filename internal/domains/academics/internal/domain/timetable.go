package domain

import (
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/academics/api"
)

func clock(s string) bool {
	t, err := time.Parse("15:04", s)
	return err == nil && t.Format("15:04") == s
}
func NormalizeEntry(d api.Detail) (api.Detail, error) {
	var err error
	if d.Title, err = label(d.Title, 80, true); err != nil {
		return d, err
	}
	if d.Location, err = label(d.Location, 80, false); err != nil {
		return d, err
	}
	if d.Teacher, err = label(d.Teacher, 48, false); err != nil {
		return d, err
	}
	if !clock(d.Begins) || !clock(d.Ends) || d.Begins >= d.Ends {
		return d, api.ErrInvalid
	}
	if d.Date != "" {
		if _, err = date(d.Date); err != nil || d.Teacher != "" || d.FirstWeek != 0 || d.LastWeek != 0 || d.Weekday != 0 || d.Step != 0 {
			return d, api.ErrInvalid
		}
	} else if d.Weekday < 1 || d.Weekday > 7 || d.FirstWeek < 1 || d.LastWeek < d.FirstWeek || d.LastWeek > 52 || d.Step != 1 && d.Step != 2 {
		return d, api.ErrInvalid
	}
	return d, nil
}

func (t teachingDay) occurs(d api.Detail) bool {
	if d.Date != "" {
		return d.Date == t.date
	}
	if t.teaching < 0 || t.teaching%7+1 != d.Weekday {
		return false
	}
	w := t.teaching/7 + 1
	return d.FirstWeek <= w && w <= d.LastWeek && (w-d.FirstWeek)%d.Step == 0
}
func overlaps(a, b api.Detail) bool { return a.Begins < b.Ends && b.Begins < a.Ends }

// Check the modified entry over the entire effective calendar. Conflicts
// introduced by later school changes do not block editing unrelated entries.
func (c Calendar) Check(id uuid.UUID, d api.Detail, entries []api.Entry) error {
	if d.Date != "" && c.offset(d.Date) < 0 || d.LastWeek > c.weeks {
		return api.ErrInvalid
	}
	for i := range c.weeks * 7 {
		day := c.Day(i)
		if !day.occurs(d) {
			continue
		}
		for _, e := range entries {
			if e.ID != id && overlaps(e.Detail, d) && day.occurs(e.Detail) {
				return api.ErrOverlap
			}
		}
	}
	return nil
}
func (c Calendar) Days(week int, entries []api.Entry) []api.Day {
	result := make([]api.Day, 7)
	for index := range result {
		t := c.Day((week-1)*7 + index)
		d := api.Day{Date: t.date, Reason: t.adjustment.Reason, Follows: t.adjustment.Follows, Items: []api.Occurrence{}}
		// Entries are ordered by start. The longest-running prior interval
		// overlaps this one iff any prior interval does.
		latest := ""
		at := 0
		for _, e := range entries {
			if !t.occurs(e.Detail) {
				continue
			}
			overlap := latest > e.Begins
			if overlap {
				d.Items[at].Conflict = true
			}
			if e.Ends > latest {
				latest, at = e.Ends, len(d.Items)
			}
			d.Items = append(d.Items, api.Occurrence{EntryID: e.ID, Conflict: overlap})
		}
		result[index] = d
	}
	return result
}
