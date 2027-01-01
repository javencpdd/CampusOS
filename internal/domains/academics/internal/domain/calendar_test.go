package domain

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/academics/api"
)

func regular() api.Rules {
	return api.Rules{Name: "春季", StartsOn: "2024-02-26", Weeks: 4, Adjustments: []api.Adjustment{
		{Date: "2024-03-02", Follows: "2024-02-26", Reason: "补周一"},
		{Date: "2024-02-26", Reason: "停课"},
	}}
}
func maths() api.Detail {
	return api.Detail{Title: "微积分", Begins: "08:00", Ends: "09:30", FirstWeek: 1, LastWeek: 4, Weekday: 1, Step: 2}
}

func TestRealTeachingDates(t *testing.T) {
	rules, err := Normalize(regular())
	if err != nil || rules.Adjustments[0].Date != "2024-02-26" {
		t.Fatal(rules, err)
	}
	c := New(rules)
	for on, want := range map[string]int{"2023-12-22": 1, "2024-02-29": 1, "2024-03-04": 2, "2024-03-24": 4, "2024-03-25": 4} {
		if n, err := c.Week("", on); n != want || err != nil {
			t.Fatal(on, n, err)
		}
	}
	for _, bad := range []string{"0", "-1", "05", "5", "2.2"} {
		if _, err = c.Week(bad, ""); err == nil {
			t.Fatal("accepted", bad)
		}
	}
	d := maths()
	var actual []string
	for n := range 28 {
		if t := c.Day(n); t.occurs(d) {
			actual = append(actual, t.date)
		}
	}
	if !slices.Equal(actual, []string{"2024-03-02", "2024-03-11"}) {
		t.Fatal(actual)
	}
	d.Date = "2024-02-26"
	if !c.Day(0).occurs(d) || c.Day(5).occurs(d) {
		t.Fatal("a personal event moved with a teaching day")
	}
}

func TestTimetableConflict(t *testing.T) {
	c := New(regular())
	class := api.Entry{ID: uuid.New(), Detail: maths()}
	appointment := api.Entry{ID: uuid.New(), Detail: api.Detail{Title: "约谈", Begins: "09:00", Ends: "10:00", Date: "2024-03-02"}}
	entries := []api.Entry{class, appointment}
	if err := c.Check(appointment.ID, appointment.Detail, entries); err != api.ErrOverlap {
		t.Fatal(err)
	}
	day := c.Days(1, entries)[5]
	if day.Follows != "2024-02-26" || len(day.Items) != 2 || !day.Items[0].Conflict || !day.Items[1].Conflict {
		t.Fatal(day)
	}
	appointment.Begins = "09:30"
	if err := c.Check(appointment.ID, appointment.Detail, entries); err != nil {
		t.Fatal("adjacent times", err)
	}
	if err := c.Check(class.ID, class.Detail, entries[:1]); err != nil {
		t.Fatal("self collision", err)
	}
	even := class.Detail
	even.FirstWeek = 2
	if err := c.Check(uuid.Nil, even, entries); err != nil {
		t.Fatal("odd and even", err)
	}
	even.LastWeek = 5
	if err := c.Check(uuid.Nil, even, nil); err != api.ErrInvalid {
		t.Fatal(err)
	}
}

func TestRejectIncoherentCalendarAndEntries(t *testing.T) {
	for _, edit := range []func(*api.Rules){
		func(r *api.Rules) { r.Weeks = 0 }, func(r *api.Rules) { r.StartsOn = "2024-02-29" },
		func(r *api.Rules) { r.Adjustments[1].Date = r.Adjustments[0].Date },
		func(r *api.Rules) { r.Adjustments[0].Follows = r.Adjustments[0].Date },
		func(r *api.Rules) { r.Adjustments[0].Follows = "2024-02-25" },
		func(r *api.Rules) { r.Adjustments[0].Date = "2024-03-25" },
	} {
		r := regular()
		edit(&r)
		if _, err := Normalize(r); err != api.ErrInvalid {
			t.Fatal(r)
		}
	}
	for _, edit := range []func(*api.Detail){
		func(d *api.Detail) { d.Step = 0 }, func(d *api.Detail) { d.Title = " " },
		func(d *api.Detail) { d.FirstWeek = 5 }, func(d *api.Detail) { d.Begins = "8:00" },
		func(d *api.Detail) { d.Ends = d.Begins }, func(d *api.Detail) { d.Ends = "24:00" },
		func(d *api.Detail) { d.Weekday = 8 }, func(d *api.Detail) { d.Date = "2024-03-06" },
	} {
		d := maths()
		edit(&d)
		if _, err := NormalizeEntry(d); err != api.ErrInvalid {
			t.Fatal(d)
		}
	}
}
