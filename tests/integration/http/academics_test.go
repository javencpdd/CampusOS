package http_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/academics/api"
)

const terms = "/api/admin/terms"

func spring() api.Manage {
	return api.Manage{CommandID: uuid.New(), Rules: api.Rules{Name: "2027 春季", StartsOn: "2027-03-01", Weeks: 16, Adjustments: []api.Adjustment{}}}
}
func course() api.Save {
	return api.Save{Change: api.Change{CommandID: uuid.New(), TermRevision: 1}, Detail: api.Detail{Title: "数据结构", Teacher: "张老师", Location: "春晖楼 302", Begins: "09:00", Ends: "10:30", Weekday: 1, FirstWeek: 1, LastWeek: 16, Step: 1}}
}
func timetable(id uuid.UUID) string { return "/api/timetable/" + id.String() }

func TestAcademicsPrivateSchedulesAndCalendar(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	reviewer := s.withReviewer(t, owner)
	student := s.signedIn(t, s.data.Reader)
	other := s.signedIn(t, s.data.Author)
	in := spring()
	reviewer.request(t, "POST", terms, in, 403)
	reviewer.request(t, "GET", terms, nil, 403)
	student.request(t, "POST", terms, in, 401)
	newBrowser(t, s.root).request(t, "GET", "/api/terms", nil, 401)
	term := response[api.Reference](t, owner, "POST", terms, in, 201)
	if term.Revision != 1 || term != response[api.Reference](t, owner, "POST", terms, in, 201) {
		t.Fatal(term)
	}
	owner.request(t, "POST", terms, spring(), 409)
	alternate := spring()
	alternate.Name = "第三学期"
	alternate.StartsOn = "2027-08-02"
	alternate.Weeks = 5
	next := response[api.Reference](t, owner, "POST", terms, alternate, 201)
	list := response[api.Catalog](t, student, "GET", "/api/terms", nil, 200)
	if len(list.Terms) != 2 || list.Terms[1].ID != term.ID || list.Terms[0].ID != next.ID || list.Today == "" {
		t.Fatal(list)
	}
	path := timetable(term.ID)
	school := terms + "/" + term.ID.String()
	read := func(b browser) api.Timetable { return response[api.Timetable](t, b, "GET", path+"?week=1", nil, 200) }
	owner.request(t, "GET", path, nil, 401)
	student.request(t, "GET", path+"?week=17", nil, 400)
	student.request(t, "GET", path+"?ownerId="+s.data.Author.Account.ID.String(), nil, 400)
	empty := read(student)
	if empty.Revision != 0 || empty.Entries == nil || len(empty.Days) != 7 || empty.Days[0].Date != "2027-03-01" {
		t.Fatal(empty)
	}
	add := course()
	write := path + "/entries"
	if got := simultaneous(t, student, "POST", write, add, add); !slices.Equal(got, []int{200, 200}) {
		t.Fatal(got)
	}
	one := read(student)
	if one.Revision != 1 || len(one.Entries) != 1 || one.Entries[0].Teacher != add.Teacher || len(one.Days[0].Items) != 1 {
		t.Fatal(one)
	}
	entry := one.Entries[0].ID
	if raw := read(other); raw.Revision != 0 || len(raw.Entries) > 0 {
		t.Fatal(raw)
	}
	other.request(t, "PUT", write+"/"+entry.String(), add, 404)
	other.request(t, "POST", write+"/"+entry.String()+"/remove", add.Change, 404)
	if len(response[api.Timetable](t, student, "GET", timetable(next.ID), nil, 200).Entries) > 0 {
		t.Fatal("cross-term entries")
	}
	student.request(t, "POST", timetable(next.ID)+"/entries", course(), 400)
	overlap := course()
	overlap.ExpectedRevision = 1
	overlap.FirstWeek = 11
	raw, _ := student.request(t, "POST", write, overlap, 409)
	if !bytes.Contains(raw, []byte("schedule_overlap")) {
		t.Fatal(string(raw))
	}
	visit := api.Save{Change: api.Change{CommandID: uuid.New(), ExpectedRevision: 1, TermRevision: 1}, Detail: api.Detail{Date: "2027-03-06", Title: "社团面试", Begins: "09:30", Ends: "10:00"}}
	student.request(t, "POST", write, visit, 200)
	in.ExpectedRevision = 1
	in.CommandID = uuid.New()
	in.Weeks = 15
	raw, _ = owner.request(t, "PUT", school, in, 409)
	if !bytes.Contains(raw, []byte("term_would_exclude_entries")) {
		t.Fatal(string(raw))
	}
	in.Weeks = 16
	in.StartsOn = "2027-03-08"
	owner.request(t, "PUT", school, in, 409)
	in.StartsOn = "2027-03-01"
	in.Adjustments = []api.Adjustment{{Date: "2027-03-06", Follows: "2027-03-01", Reason: "补课"}, {Date: "2027-03-01", Reason: "休息"}}
	owner.request(t, "PUT", school, in, 200)
	adjusted := read(student)
	saturday := adjusted.Days[5]
	if len(adjusted.Days[0].Items) != 0 || len(saturday.Items) != 2 || !saturday.Items[0].Conflict || !saturday.Items[1].Conflict || saturday.Follows != "2027-03-01" {
		t.Fatal(adjusted)
	}
	visit.CommandID = uuid.New()
	visit.Begins = "10:30"
	visit.Ends = "11:00"
	visit.ExpectedRevision = 2
	meeting := write + "/" + adjusted.Entries[1].ID.String()
	student.request(t, "PUT", meeting, visit, 409)
	visit.TermRevision = 2
	student.request(t, "PUT", meeting, visit, 200)
	if day := read(student).Days[5]; day.Items[0].Conflict || day.Items[1].Conflict {
		t.Fatal(day)
	}
	del := api.Change{CommandID: uuid.New(), ExpectedRevision: 3, TermRevision: 2}
	student.request(t, "POST", meeting+"/remove", del, 200)
	student.request(t, "POST", meeting+"/remove", del, 200)
	if got := read(student); len(got.Entries) != 1 || got.Revision != 4 || got.Entries[0].ID != entry {
		t.Fatal(got)
	}
}

func TestAcademicsClosureAndRollback(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	student := s.signedIn(t, s.data.Author)
	for _, closeFirst := range []bool{false, true} {
		in := spring()
		if closeFirst {
			in.Name = "2028 春季"
			in.StartsOn = "2028-03-06"
		}
		term := response[api.Reference](t, owner, "POST", terms, in, 201)
		path := timetable(term.ID)
		write := path + "/entries"
		school := terms + "/" + term.ID.String()
		add := course()
		s.exec(t, "ALTER TABLE events.outbox ADD CONSTRAINT no_timetable CHECK(name<>'academics.timetable.changed') NOT VALID")
		student.request(t, "POST", write, add, 503)
		s.exec(t, "ALTER TABLE events.outbox DROP CONSTRAINT no_timetable")
		var count int
		if err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM academics.timetables WHERE term_id=$1", term.ID).Scan(&count); err != nil || count != 0 {
			t.Fatal("orphan timetable", count, err)
		}
		in.ExpectedRevision = 1
		in.Closed = true
		in.CommandID = uuid.New()
		closeTerm := func() <-chan int { return sendCommand(t, owner, "PUT", school, in, nil) }
		save := func() <-chan int { return sendCommand(t, student, "POST", write, add, nil) }
		first, second, want, size := save, closeTerm, 200, 1
		if closeFirst {
			first, second, want, size = closeTerm, save, 409, 0
		}
		if x, y := s.orderedOnRow(t, "SELECT id FROM academics.terms WHERE id=$1 FOR UPDATE", term.ID, first, second); x != 200 || y != want {
			t.Fatal(x, y)
		}
		read := response[api.Timetable](t, student, "GET", path, nil, 200)
		if !read.Term.Closed || len(read.Entries) != size {
			t.Fatal(read)
		}
		add.ExpectedRevision = read.Revision
		add.TermRevision = 2
		add.CommandID = uuid.New()
		raw, _ := student.request(t, "POST", write, add, 409)
		if !bytes.Contains(raw, []byte("term_closed")) {
			t.Fatal(string(raw))
		}
		in.CommandID = uuid.New()
		in.ExpectedRevision = 2
		in.Closed = false
		owner.request(t, "PUT", school, in, 200)
		add.TermRevision = 3
		add.Weekday = 3
		alt := add
		alt.CommandID = uuid.New()
		alt.Title = "同时占用"
		if statuses := simultaneous(t, student, "POST", write, add, alt); !slices.Equal(statuses, []int{200, 409}) {
			t.Fatal(statuses)
		}
	}
}
