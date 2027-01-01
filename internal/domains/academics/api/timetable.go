package api

import "github.com/google/uuid"

// Courses use ISO weekdays. One-off personal arrangements have an actual
// calendar date instead and are never moved by teaching-day overrides.
type Detail struct {
	Title     string `json:"title"`
	Location  string `json:"location,omitempty"`
	Teacher   string `json:"teacher,omitempty"`
	Begins    string `json:"begins"`
	Ends      string `json:"ends"`
	Weekday   int    `json:"weekday,omitempty"`
	FirstWeek int    `json:"firstWeek,omitempty"`
	LastWeek  int    `json:"lastWeek,omitempty"`
	Step      int    `json:"step,omitempty"`
	Date      string `json:"date,omitempty"`
}
type Entry struct {
	ID uuid.UUID `json:"id"`
	Detail
}
type Change struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	TermRevision     int64     `json:"termRevision"`
}
type Save struct {
	Change
	Detail
}
type WeekQuery struct {
	Week string `json:"week,omitempty"`
}
type Occurrence struct {
	EntryID  uuid.UUID `json:"entryId"`
	Conflict bool      `json:"conflict"`
}
type Day struct {
	Date    string       `json:"date"`
	Follows string       `json:"follows,omitempty"`
	Reason  string       `json:"reason,omitempty"`
	Items   []Occurrence `json:"items"`
}
type Timetable struct {
	Term     Term    `json:"term"`
	Revision int64   `json:"revision"`
	Today    string  `json:"today"`
	Week     int     `json:"week"`
	Days     []Day   `json:"days"`
	Entries  []Entry `json:"entries"`
}
