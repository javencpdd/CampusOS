package domain

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/campusos/CampusOS/internal/domains/academics/api"
)

func label(s string, limit int, required bool) (string, error) {
	s = strings.TrimSpace(s)
	if required && s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > limit ||
		strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) || unicode.Is(unicode.Bidi_Control, r) }) >= 0 {
		return "", api.ErrInvalid
	}
	return s, nil
}
func date(s string) (time.Time, error) {
	day, err := time.Parse(time.DateOnly, s)
	if err != nil || day.Year() < 1 || day.Year() > 9998 || day.Format(time.DateOnly) != s {
		return time.Time{}, api.ErrInvalid
	}
	return day, nil
}
func Normalize(r api.Rules) (api.Rules, error) {
	start, err := date(r.StartsOn)
	if err != nil || start.Weekday() != time.Monday || r.Weeks < 1 || r.Weeks > 52 || len(r.Adjustments) > r.Weeks*7 {
		return api.Rules{}, api.ErrInvalid
	}
	if r.Name, err = label(r.Name, 48, true); err != nil {
		return api.Rules{}, err
	}
	end := start.AddDate(0, 0, r.Weeks*7)
	seen := map[string]bool{}
	valid := func(s string) bool {
		day, err := date(s)
		return err == nil && !day.Before(start) && day.Before(end)
	}
	out := make([]api.Adjustment, 0, len(r.Adjustments))
	for _, a := range r.Adjustments {
		if !valid(a.Date) || seen[a.Date] || a.Follows != "" && (!valid(a.Follows) || a.Follows == a.Date) {
			return api.Rules{}, api.ErrInvalid
		}
		if a.Reason, err = label(a.Reason, 64, true); err != nil {
			return api.Rules{}, err
		}
		seen[a.Date] = true
		out = append(out, a)
	}
	slices.SortFunc(out, func(a, b api.Adjustment) int { return strings.Compare(a.Date, b.Date) })
	r.Adjustments = out
	return r, nil
}

// Dates are civil days. UTC is used for date arithmetic only. The caller
// supplies the campus's local date when selecting the initial week.
type Calendar struct {
	start time.Time
	weeks int
	moves map[string]api.Adjustment
}

func New(r api.Rules) Calendar {
	first, _ := date(r.StartsOn)
	c := Calendar{first, r.Weeks, map[string]api.Adjustment{}}
	for _, a := range r.Adjustments {
		c.moves[a.Date] = a
	}
	return c
}
func (c Calendar) offset(s string) int {
	t, err := date(s)
	if err != nil || t.Before(c.start) || !t.Before(c.start.AddDate(0, 0, c.weeks*7)) {
		return -1
	}
	return int(t.Sub(c.start) / (24 * time.Hour))
}
func (c Calendar) Week(value, today string) (int, error) {
	if value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > c.weeks || strconv.Itoa(n) != value {
			return 0, api.ErrInvalid
		}
		return n, nil
	}
	if today < c.start.Format(time.DateOnly) {
		return 1, nil
	}
	n := c.offset(today)
	if n < 0 {
		return c.weeks, nil
	}
	return n/7 + 1, nil
}

type teachingDay struct {
	date       string
	teaching   int
	adjustment api.Adjustment
}

func (c Calendar) Day(i int) teachingDay {
	d := c.start.AddDate(0, 0, i).Format(time.DateOnly)
	t := teachingDay{date: d, teaching: i}
	if a, ok := c.moves[d]; ok {
		// Follows always refers to the regular timetable, never another override.
		// In particular, a make-up date may refer to a cancelled original day.
		t.adjustment = a
		t.teaching = c.offset(a.Follows)
	}
	return t
}
