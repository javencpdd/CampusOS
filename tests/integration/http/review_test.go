package http_test

import (
	"bytes"
	"crypto/rand"
	"slices"
	"testing"

	"github.com/google/uuid"

	content "github.com/campusos/CampusOS/internal/domains/community/api"
	users "github.com/campusos/CampusOS/internal/domains/identity"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func (s instance) report() api.Report {
	return api.Report{CommandID: uuid.New(), Target: api.Target{ID: s.data.Shared.ID, Revision: s.data.Shared.Revision, Kind: "thread"}, Reason: "举报人填写的保密备注"}
}
func decision(v api.Version, revision int64, action string) api.Decision {
	return api.Decision{CommandID: uuid.New(), Action: action, ExpectedRevision: v.Revision, TargetRevision: revision, Reason: "审核理由 " + action}
}
func (s instance) thirdUser(t *testing.T) browser {
	t.Helper()
	p := fixtures.Person{Login: "another", Password: rand.Text()}
	if _, err := users.New(db.New(s.pool)).CreateAccount(t.Context(), identity.CreateAccount{
		Kind: identity.User, Login: p.Login, Password: p.Password, DisplayName: "另一位同学",
	}); err != nil {
		t.Fatal(err)
	}
	return s.signedIn(t, p)
}
func (s instance) withReviewer(t *testing.T, b browser) browser {
	t.Helper()
	reviewer := s.provisionReviewer(t, b)
	b.request(t, "PUT", "/api/admin/roles", s.grant(identity.Reviewer), 200)
	return reviewer
}

func TestReportAndWithdrawalWithIndependentAppeal(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	reviewer := s.withReviewer(t, owner)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	in := s.report()
	author.request(t, "POST", "/api/reports", in, 403)
	wrong := in
	wrong.Target.ID = s.data.Private.ID
	reader.request(t, "POST", "/api/reports", wrong, 404)
	wrong = in
	wrong.Target.Revision = 2
	reader.request(t, "POST", "/api/reports", wrong, 409)
	v := response[api.Version](t, reader, "POST", "/api/reports", in, 201)
	if v.ID == uuid.Nil || v.Revision != 1 || v != response[api.Version](t, reader, "POST", "/api/reports", in, 201) {
		t.Fatal(v)
	}
	duplicate := in
	duplicate.CommandID = uuid.New()
	reader.request(t, "POST", "/api/reports", duplicate, 409)
	path := "/api/admin/review/cases/" + v.ID.String()
	decisions := path + "/decisions"
	queue := "/api/admin/review/cases?boardId=" + s.data.Board.ID.String()
	reader.request(t, "GET", "/api/review/cases/"+v.ID.String(), nil, 403)
	if p := response[api.Page](t, reviewer, "GET", queue, nil, 200); len(p.Items) != 1 || p.Items[0].Count != 1 || p.Items[0].Revision != 1 {
		t.Fatal(p)
	}
	before := response[api.Detail](t, owner, "GET", path, nil, 200)
	if before.Title == "" || before.Body == "" || !slices.Contains(before.Actions, "withdraw") || len(before.Reports) != 1 || before.Reports[0].Text != in.Reason {
		t.Fatal(before)
	}
	withdraw := decision(v, 1, "withdraw")
	after := response[api.Version](t, reviewer, "POST", decisions, withdraw, 200)
	if after.Revision != 2 || after.ID != v.ID || after != response[api.Version](t, reviewer, "POST", decisions, withdraw, 200) {
		t.Fatal(after)
	}
	owner.request(t, "POST", decisions, decision(v, 1, "dismiss"), 409)
	wrongDecision := withdraw
	wrongDecision.Reason = "调整原因"
	reviewer.request(t, "POST", decisions, wrongDecision, 409)
	reader.request(t, "POST", "/api/reports", in, 404)
	for _, b := range []browser{author, reader} {
		b.request(t, "GET", "/api/threads/"+in.ID.String(), nil, 404)
		for _, scope := range []string{"members", "mine"} {
			raw, _ := b.request(t, "GET", "/api/threads?scope="+scope, nil, 200)
			for _, secret := range []string{before.Title, before.Body, in.ID.String()} {
				if bytes.Contains(raw, []byte(secret)) {
					t.Fatal("withdrawn content in list")
				}
			}
		}
	}
	if p := response[api.Page](t, owner, "GET", queue, nil, 200); len(p.Items) != 0 {
		t.Fatal(p)
	}
	if p := response[api.Page](t, owner, "GET", queue+"&view=history", nil, 200); len(p.Items) != 1 || p.Items[0].State != api.Withdrawn {
		t.Fatal(p)
	}
	closed := response[api.Detail](t, owner, "GET", path, nil, 200)
	if closed.Title != "" || closed.Body != "" || len(closed.History) != 1 || closed.History[0].TargetRevision != 2 || closed.CurrentRevision != 2 {
		t.Fatal(closed)
	}
	reports := response[api.PersonalPage](t, reader, "GET", "/api/my/cases?view=reports", nil, 200)
	if len(reports.Items) != 1 || reports.Items[0].Reason != in.Reason || reports.Items[0].State != api.Withdrawn {
		t.Fatal(reports)
	}
	actions := response[api.PersonalPage](t, author, "GET", "/api/my/cases?view=actions", nil, 200)
	if len(actions.Items) != 1 || actions.Items[0].Reason != withdraw.Reason {
		t.Fatal(actions)
	}
	raw, _ := author.request(t, "GET", "/api/my/cases?view=actions", nil, 200)
	if bytes.Contains(raw, []byte(in.Reason)) || bytes.Contains(raw, []byte(s.data.Reader.Account.ID.String())) {
		t.Fatal("reporter exposed to author")
	}
	appeals := "/api/my/cases/" + v.ID.String() + "/appeals"
	appeal := api.Appeal{CommandID: uuid.New(), ExpectedRevision: after.Revision, Reason: "请由他人复核"}
	reader.request(t, "POST", appeals, appeal, 404)
	requested := response[api.Version](t, author, "POST", appeals, appeal, 200)
	if requested.Revision != 3 || requested != response[api.Version](t, author, "POST", appeals, appeal, 200) {
		t.Fatal(requested)
	}
	reviewer.request(t, "POST", decisions, decision(requested, 2, "restore"), 403)
	disqualified, _ := reviewer.request(t, "GET", path, nil, 200)
	if bytes.Contains(disqualified, []byte(appeal.Reason)) || bytes.Contains(disqualified, []byte(before.Title)) {
		t.Fatal("appeal evidence exposed to original decision maker")
	}
	detail := response[api.Detail](t, owner, "GET", path, nil, 200)
	if detail.Body != before.Body || !slices.Contains(detail.Actions, "restore") {
		t.Fatal(detail)
	}
	owner.request(t, "POST", decisions, decision(requested, 1, "restore"), 409)
	owner.request(t, "POST", decisions, decision(requested, 2, "restore"), 200)
	post := response[content.Thread](t, reader, "GET", "/api/threads/"+in.ID.String(), nil, 200)
	if post.Revision != 3 || post.Body != before.Body {
		t.Fatal(post)
	}
	final := response[api.Detail](t, owner, "GET", path, nil, 200)
	if len(final.History) != 3 || final.Case.State != api.Restored || final.CurrentRevision != 3 {
		t.Fatal(final)
	}
	var events, actionsCount int
	if err := s.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM events.outbox WHERE resource_id=$1 AND name IN ('community.thread.withdrawn','community.thread.restored')),
 (SELECT count(*) FROM moderation.actions WHERE case_id=$2)`, post.ID, v.ID).Scan(&events, &actionsCount); err != nil || events != 2 || actionsCount != 3 {
		t.Fatal(events, actionsCount, err)
	}
}

func TestReviewBoundToScopeAndNewComplaints(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	moderator := s.signedIn(t, s.data.Reader)
	other := s.thirdUser(t)
	owner.request(t, "PUT", "/api/admin/roles", s.grant(identity.Moderator), 200)
	id := response[api.Version](t, other, "POST", "/api/reports", s.report(), 201)
	path := "/api/review/cases/" + id.ID.String()
	queue := "/api/review/cases?boardId=" + s.data.Board.ID.String()
	if p := response[api.Page](t, moderator, "GET", queue, nil, 200); len(p.Items) != 1 {
		t.Fatal(p)
	}
	moderator.request(t, "GET", "/api/review/cases?boardId="+uuid.NewString(), nil, 403)
	d := response[api.Detail](t, moderator, "GET", path, nil, 200)
	if !slices.Equal(d.Actions, []string{"escalate", "dismiss"}) {
		t.Fatal(d.Actions)
	}
	moderator.request(t, "POST", path+"/decisions", decision(id, 1, "withdraw"), 403)
	escalated := response[api.Version](t, moderator, "POST", path+"/decisions", decision(id, 1, "escalate"), 200)
	if escalated.Revision != 2 {
		t.Fatal(escalated)
	}
	if p := response[api.Page](t, moderator, "GET", queue, nil, 200); len(p.Items) != 0 {
		t.Fatal(p)
	}
	moderator.request(t, "POST", path+"/decisions", decision(escalated, 1, "dismiss"), 409)
	again := response[api.Version](t, moderator, "POST", "/api/reports", s.report(), 201)
	if again.ID != id.ID || again.Revision != 3 {
		t.Fatal(again)
	}
	moderator.request(t, "GET", path, nil, 403)
	adminPath := "/api/admin/review/cases/" + id.ID.String() + "/decisions"
	owner.request(t, "POST", adminPath, decision(escalated, 1, "withdraw"), 409)
	owner.request(t, "POST", adminPath, decision(again, 1, "dismiss"), 200)
	moderator.request(t, "GET", "/api/threads/"+s.data.Shared.ID.String(), nil, 200)
}

func TestReviewQueuesUseBoundCursorsAndPublishedTargets(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	author := s.signedIn(t, s.data.Author)
	user := s.signedIn(t, s.data.Reader)
	mod := s.thirdUser(t)
	grant := s.grant(identity.Moderator)
	grant.Login = "another"
	owner.request(t, "PUT", "/api/admin/roles", grant, 200)
	owner.request(t, "GET", "/api/admin/review/cases", nil, 400)
	url := "/api/review/cases?boardId=" + s.data.Board.ID.String()
	own := "/api/my/cases?view=reports"
	mod.request(t, "GET", url+"&view=all", nil, 400)
	var latest api.Version
	for range 22 {
		thread := response[content.Reference](t, author, "POST", "/api/threads", s.thread(), 201)
		in := s.report()
		in.Target.ID = thread.ID
		latest = response[api.Version](t, user, "POST", "/api/reports", in, 201)
	}
	page := response[api.Page](t, mod, "GET", url, nil, 200)
	if len(page.Items) != 20 || page.NextCursor == "" || page.Items[0].ID != latest.ID {
		t.Fatal("first case page")
	}
	next := response[api.Page](t, mod, "GET", url+"&cursor="+page.NextCursor, nil, 200)
	if len(next.Items) != 2 || next.NextCursor != "" {
		t.Fatal("second case page")
	}
	mod.request(t, "GET", url+"&view=history&cursor="+page.NextCursor, nil, 400)
	owner.request(t, "GET", "/api/admin/review/cases?boardId="+s.data.Board.ID.String()+"&cursor="+page.NextCursor, nil, 400)
	mine := response[api.PersonalPage](t, user, "GET", own, nil, 200)
	if len(mine.Items) != 20 || mine.NextCursor == "" {
		t.Fatal("first personal page")
	}
	user.request(t, "GET", own+"&cursor="+page.NextCursor, nil, 400)
	if p := response[api.PersonalPage](t, user, "GET", own+"&cursor="+mine.NextCursor, nil, 200); len(p.Items) != 2 || p.NextCursor != "" {
		t.Fatal("second personal page")
	}
	// Simulate an edit after the report. No stale case may act on a newer version.
	s.exec(t, "UPDATE community.threads SET revision=revision+1 WHERE id=$1", page.Items[0].Target.ID)
	path := "/api/admin/review/cases/" + latest.ID.String()
	owner.request(t, "GET", path, nil, 409)
	owner.request(t, "POST", path+"/decisions", decision(latest, 1, "withdraw"), 409)
	s.countDecision(t, latest.ID, 0)
	s.exec(t, "UPDATE community.boards SET enabled=false WHERE id=$1", s.data.Board.ID)
	mod.request(t, "GET", url, nil, 404)
	owner.request(t, "GET", path, nil, 404)
	if boards := response[content.BoardList](t, mod, "GET", "/api/review/boards", nil, 200); len(boards.Items) != 0 {
		t.Fatal("disabled board offered for review")
	}
}
