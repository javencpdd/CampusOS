package http_test

import (
	"bytes"
	"testing"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
)

func TestReviewHintsRequireAnUnchangedAdminQueue(t *testing.T) {
	t.Parallel()
	s, b, pub := startExtensions(t)
	reviewer := s.withReviewer(t, b)
	reader := s.signedIn(t, s.data.Reader)
	b.request(t, "PUT", "/api/admin/roles", s.grant(identity.Moderator), 200)
	v := response[api.Version](t, reader, "POST", "/api/reports", s.report(), 201)
	s.exec(t, `UPDATE moderation.cases SET created_at=clock_timestamp()-interval '25 hours' WHERE id=$1`, v.ID)
	list := "/api/admin/review/cases?boardId=" + s.data.Board.ID.String()
	const run = "/api/admin/review/queue/hints"
	page := func() api.AdminPage { t.Helper(); return response[api.AdminPage](t, reviewer, "GET", list, nil, 200) }
	if page().HintRef != "" {
		t.Fatal("no installation")
	}
	p := addPackage(t, b, pub.Bundle(t, "1.0.0"))
	path := installPackage(t, b, p, "积压")
	b.request(t, "POST", path+"approve", approval(1, p, s.data.Board.ID), 200)
	if page().HintRef != "" {
		t.Fatal("approved but not enabled")
	}
	b.request(t, "POST", path+"enable", extAction(2), 200)
	q := page()
	if len(q.Items) != 1 || q.HintRef == "" {
		t.Fatal("no active reference")
	}
	in := api.HintRequest{Reference: q.HintRef}
	data, _ := reader.request(t, "GET", "/api/review/cases?boardId="+s.data.Board.ID.String(), nil, 200)
	if bytes.Contains(data, []byte("hintRef")) {
		t.Fatal("moderator got admin reference")
	}
	reader.request(t, "POST", run, in, 401)
	b.request(t, "POST", run, in, 404)
	reviewer.request(t, "POST", run, map[string]string{"reference": in.Reference, "caseId": v.ID.String()}, 400)
	hints := response[api.Hints](t, reviewer, "POST", run, in, 200)
	if len(hints.Items) != 1 || hints.Items[0].Version != v || hints.Items[0].Hint != "backlog" {
		t.Fatal(hints)
	}
	i := extDirectory(t, b).Installations[0]
	if i.LastResult != "completed" || i.LastRun == "" || i.Revision != 3 {
		t.Fatal(i)
	}
	s.thirdUser(t).request(t, "POST", "/api/reports", s.report(), 201)
	reviewer.request(t, "POST", run, in, 409)
	q = page()
	in.Reference = q.HintRef
	b.request(t, "POST", path+"disable", extAction(3), 200)
	reviewer.request(t, "POST", run, in, 409)
	if disabled := page(); disabled.HintRef != "" || len(disabled.Items) != 1 {
		t.Fatal("queue broken on disable")
	}
	b.request(t, "POST", path+"approve", approval(4, p, s.data.Board.ID), 200)
	b.request(t, "POST", path+"enable", extAction(5), 200)
	reviewer.request(t, "POST", run, in, 409)
	in.Reference = page().HintRef
	revoke := s.grant(identity.Reviewer)
	revoke.CommandID = uuid.New()
	revoke.ExpectedRevision = 1
	revoke.Active = false
	b.request(t, "PUT", "/api/admin/roles", revoke, 200)
	reviewer.request(t, "POST", run, in, 403)
	var count int
	if err := s.pool.QueryRow(t.Context(), `SELECT count(*) FROM audit.entries WHERE action IN ('extensions.hints.started','extensions.hints.completed') AND resource_id=$1`, i.ID).Scan(&count); err != nil || count != 2 {
		t.Fatal(count, err)
	}
}
