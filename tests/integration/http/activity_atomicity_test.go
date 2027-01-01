package http_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	review "github.com/campusos/CampusOS/internal/domains/moderation/api"
	aid "github.com/campusos/CampusOS/internal/domains/mutualaid/api"
)

func TestCampusActivitiesWithdrawOrder(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	owner := s.owner(t)
	for _, first := range []string{"withdraw", "accept"} {
		t.Run(first, func(t *testing.T) {
			post := response[forum.Reference](t, author, "POST", aidPath, s.requestAid(), 201)
			report := s.report()
			report.ID = post.ID
			filed := response[review.Version](t, reader, "POST", "/api/reports", report, 201)
			path := aidPath + "/" + post.ID.String()
			action := activityChange("accept", 1)
			reviewPath := "/api/admin/review/cases/" + filed.ID.String() + "/decisions"
			accept := func() <-chan int { return sendCommand(t, reader, "POST", path+"/actions", action, nil) }
			withdraw := func() <-chan int {
				return sendCommand(t, owner, "POST", reviewPath, decision(filed, 1, "withdraw"), nil)
			}
			a, b, want, state := withdraw, accept, 404, "open"
			if first == "accept" {
				a, b, want, state = accept, withdraw, 200, "in_progress"
			}
			if x, y := s.orderedThreadCommands(t, post.ID, a, b); x != 200 || y != want {
				t.Fatal(x, y)
			}
			reader.request(t, "GET", path, nil, 404)
			reader.request(t, "POST", path+"/actions", action, 404)
			var progress, status string
			if err := s.pool.QueryRow(t.Context(), `SELECT r.state,t.status FROM mutualaid.requests r
 JOIN community.threads t ON t.id=r.thread_id WHERE t.id=$1`, post.ID).Scan(&progress, &status); err != nil || progress != state || status != "withdrawn" {
				t.Fatal(progress, status, err)
			}
		})
	}
}

func TestCampusActivitiesAtomicProjectionAndReceipt(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	in := s.listing()
	s.exec(t, "ALTER TABLE events.outbox ADD CONSTRAINT reject_listing CHECK(name<>'secondhand.listing.published')")
	author.request(t, "POST", marketPath, in, 503)
	for _, sql := range []string{"SELECT count(*) FROM secondhand.listings", "SELECT count(*) FROM community.threads WHERE kind='secondhand'",
		"SELECT count(*) FROM audit.entries WHERE action='secondhand.publish'",
		"SELECT count(*) FROM commands.receipts WHERE operation='secondhand.publish'"} {
		var n int
		if err := s.pool.QueryRow(t.Context(), sql).Scan(&n); err != nil || n != 0 {
			t.Fatal(sql, n, err)
		}
	}
	s.exec(t, "ALTER TABLE events.outbox DROP CONSTRAINT reject_listing")
	author.request(t, "POST", marketPath, in, 201)
	v := response[forum.Reference](t, author, "POST", aidPath, s.requestAid(), 201)
	path := aidPath + "/" + v.ID.String()
	input := activityChange("accept", 1)
	for _, failure := range []struct{ table, check string }{
		{"community.threads", "feed_label<>'进行中'"},
		{"audit.entries", "action<>'mutualaid.change'"},
		{"events.outbox", "name<>'mutualaid.request.changed'"},
		{"commands.receipts", "operation<>'mutualaid.change'"},
	} {
		s.exec(t, "ALTER TABLE "+failure.table+" ADD CONSTRAINT reject_aid CHECK ("+failure.check+")")
		reader.request(t, "POST", path+"/actions", input, 503)
		s.exec(t, "ALTER TABLE "+failure.table+" DROP CONSTRAINT reject_aid")
		current := response[aid.Request](t, author, "GET", path, nil, 200)
		if current.State != "open" || current.Revision != 1 || current.Participant != "" {
			t.Fatal(failure.table, current)
		}
		if list := activityFeed(t, reader, "mutualaid", false); len(list) != 1 || list[0].FeedLabel != "待参与" {
			t.Fatal(failure.table, list)
		}
		var count int
		if err := s.pool.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM commands.receipts WHERE command_id=$1)+
 (SELECT count(*) FROM events.outbox WHERE resource_id=$2 AND name='mutualaid.request.changed')+
 (SELECT count(*) FROM audit.entries WHERE resource_id=$2 AND action='mutualaid.change')`, input.CommandID, v.ID).Scan(&count); err != nil || count != 0 {
			t.Fatal(failure.table, count, err)
		}
	}
	reader.request(t, "POST", path+"/actions", input, 200)
}

func TestCampusActivitiesValidationAndThreadVersion(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	owner := s.owner(t)
	guest := newBrowser(t, s.root)
	in := s.listing()
	guest.request(t, "POST", marketPath, in, 401)
	owner.request(t, "POST", marketPath, in, 401)
	bad := in
	bad.PriceFen = -1
	author.request(t, "POST", marketPath, bad, 400)
	bad.PriceFen = 100000001
	author.request(t, "POST", marketPath, bad, 400)
	bad = in
	bad.Method = "parcel"
	author.request(t, "POST", marketPath, bad, 400)
	bad = in
	bad.Condition = "hidden"
	author.request(t, "POST", marketPath, bad, 400)
	bad = in
	bad.BoardID = uuid.New()
	author.request(t, "POST", marketPath, bad, 404)
	ask := s.requestAid()
	ask.Location = "invalid\nplace"
	author.request(t, "POST", aidPath, ask, 400)
	ask.Location = strings.Repeat("文", 81)
	author.request(t, "POST", aidPath, ask, 400)
	ask = s.requestAid()
	ask.Body = strings.Repeat("a", 20000)
	author.request(t, "POST", aidPath, ask, 400)
	ask = s.requestAid()
	ask.Category = "unknown"
	author.request(t, "POST", aidPath, ask, 400)
	v := response[forum.Reference](t, author, "POST", marketPath, in, 201)
	path := marketPath + "/" + v.ID.String() + "/actions"
	action := activityChange("sell", 1)
	action.ThreadRevision = 2
	author.request(t, "POST", path, action, 409)
	action.ThreadRevision = 1
	author.request(t, "POST", path, action, 200)
}
