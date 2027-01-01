package http_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	review "github.com/campusos/CampusOS/internal/domains/moderation/api"
	aid "github.com/campusos/CampusOS/internal/domains/mutualaid/api"
	market "github.com/campusos/CampusOS/internal/domains/secondhand/api"
)

const aidPath = "/api/mutualaid/requests"
const marketPath = "/api/secondhand/listings"

func (s instance) requestAid() aid.Open {
	return aid.Open{CommandID: uuid.New(), BoardID: s.data.Board.ID, Title: "借一本图册", Body: "周末借阅，按时归还。", Category: "request", Location: "中庭"}
}
func (s instance) listing() market.Publish {
	return market.Publish{CommandID: uuid.New(), BoardID: s.data.Board.ID, Title: "转让二手图册", Body: "只有扉页有签名。", PriceFen: 2350, Condition: "good", Method: "in_person", Location: "图书馆"}
}
func activityChange(action string, revision int64) forum.ActivityChange {
	return forum.ActivityChange{CommandID: uuid.New(), ThreadRevision: 1, ExpectedRevision: revision, Action: action}
}
func activityFeed(t *testing.T, b browser, kind string, mine bool) []forum.ThreadSummary {
	t.Helper()
	path := "/api/threads?kind=" + kind
	if mine {
		path += "&scope=mine"
	}
	page := response[forum.ThreadPage](t, b, "GET", path, nil, 200)
	for _, item := range page.Items {
		if item.Kind != kind || !mine && item.Archived || item.FeedLabel == "" {
			t.Fatal(item)
		}
	}
	return page.Items
}

func TestMutualAidConcurrentAcceptanceAndPrivacy(t *testing.T) {
	t.Parallel()
	s := start(t)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	other := s.thirdUser(t)
	in := s.requestAid()
	if got := simultaneous(t, author, "POST", aidPath, in, in); !slices.Equal(got, []int{201, 201}) {
		t.Fatal(got)
	}
	v := response[forum.Reference](t, author, "POST", aidPath, in, 201)
	path := aidPath + "/" + v.ID.String()
	actions := path + "/actions"
	if items := activityFeed(t, reader, "mutualaid", false); len(items) != 1 || items[0].ID != v.ID || items[0].FeedLabel != "待参与" || !strings.Contains(items[0].Excerpt, in.Location) {
		t.Fatal(items)
	}
	if len(activityFeed(t, reader, "secondhand", false)) != 0 {
		t.Fatal("wrong filter")
	}
	reader.request(t, "GET", "/api/threads?kind=unknown", nil, 400)
	reader.request(t, "GET", marketPath+"/"+v.ID.String(), nil, 404)
	author.request(t, "POST", actions, activityChange("accept", 1), 403)
	reader.request(t, "POST", actions, activityChange("resolve", 1), 403)
	other.request(t, "POST", actions, activityChange("close", 1), 403)
	changed := in
	changed.Title += "!"
	author.request(t, "POST", aidPath, changed, 409)
	start := make(chan struct{})
	left, right := activityChange("accept", 1), activityChange("accept", 1)
	l, r := sendCommand(t, reader, "POST", actions, left, start), sendCommand(t, other, "POST", actions, right, start)
	close(start)
	a, b := <-l, <-r
	winner, loser, accept, name := reader, other, left, s.data.Reader.Account.DisplayName
	if a == 409 && b == 200 {
		winner, loser, accept, name = other, reader, right, "另一位同学"
	} else if a != 200 || b != 409 {
		t.Fatalf("acceptance race %d %d", a, b)
	}
	if receipt := response[forum.Reference](t, winner, "POST", actions, accept, 200); receipt.Revision != 2 || receipt.ID != v.ID {
		t.Fatal(receipt)
	}
	accepted := response[aid.Request](t, author, "GET", path, nil, 200)
	if accepted.State != "in_progress" || accepted.Revision != 2 || accepted.Joined || accepted.Participant != name ||
		!slices.Equal(accepted.Actions, []string{"resolve", "release"}) {
		t.Fatal(accepted)
	}
	mine := response[aid.Request](t, winner, "GET", path, nil, 200)
	if !mine.Joined || mine.Participant != name || !slices.Equal(mine.Actions, []string{"release"}) {
		t.Fatal(mine)
	}
	raw, _ := loser.request(t, "GET", path, nil, 200)
	if bytes.Contains(raw, []byte("participant")) || bytes.Contains(raw, []byte(name)) || bytes.Contains(raw, []byte(s.data.Reader.Account.ID.String())) {
		t.Fatal("participant exposed")
	}
	loser.request(t, "POST", actions, activityChange("release", 2), 403)
	winner.request(t, "POST", actions, activityChange("release", 2), 200)
	loser.request(t, "POST", actions, activityChange("accept", 3), 200)
	author.request(t, "POST", actions, activityChange("release", 4), 200)
	winner.request(t, "POST", actions, activityChange("accept", 5), 200)
	finish := activityChange("resolve", 6)
	if got := simultaneous(t, author, "POST", actions, finish, finish); !slices.Equal(got, []int{200, 200}) {
		t.Fatal(got)
	}
	reader.request(t, "POST", actions, activityChange("release", 7), 409)
	done := response[aid.Request](t, author, "GET", path, nil, 200)
	if done.State != "resolved" || done.Revision != 7 || done.ThreadRevision != 1 || len(done.Actions) != 0 {
		t.Fatal(done)
	}
	if len(activityFeed(t, author, "mutualaid", false)) != 0 {
		t.Fatal("completed aid in active feed")
	}
	if items := activityFeed(t, author, "mutualaid", true); len(items) != 1 || !items[0].Archived || items[0].FeedLabel != "已完成" {
		t.Fatal(items)
	}
	discussion := response[forum.Thread](t, winner, "GET", "/api/threads/"+v.ID.String(), nil, 200)
	if !discussion.Archived || discussion.Revision != 1 {
		t.Fatal(discussion)
	}
}

func TestSecondhandOwnerAndTerms(t *testing.T) {
	t.Parallel()
	s := start(t)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	in := s.listing()
	v := response[forum.Reference](t, author, "POST", marketPath, in, 201)
	path := marketPath + "/" + v.ID.String()
	actions := path + "/actions"
	reader.request(t, "GET", aidPath+"/"+v.ID.String(), nil, 404)
	if items := activityFeed(t, reader, "secondhand", false); len(items) != 1 || !strings.Contains(items[0].Excerpt, "¥23.50 · 成色良好 · 当面交接 · 图书馆") {
		t.Fatal(items)
	}
	view := response[market.Listing](t, reader, "GET", path, nil, 200)
	if view.Actions == nil || len(view.Actions) != 0 || view.PriceFen != 2350 || view.State != "available" {
		t.Fatal(view)
	}
	for _, action := range []string{"sell", "reserve", "delist"} {
		reader.request(t, "POST", actions, activityChange(action, 1), 403)
	}
	author.request(t, "POST", actions, activityChange("release", 1), 409)
	author.request(t, "POST", actions, activityChange("resolve", 1), 400)
	reserve := activityChange("reserve", 1)
	author.request(t, "POST", actions, reserve, 200)
	changed := reserve
	changed.Action = "sell"
	author.request(t, "POST", actions, changed, 409)
	author.request(t, "POST", actions, activityChange("release", 2), 200)
	if got := simultaneous(t, author, "POST", actions, activityChange("sell", 3), activityChange("delist", 3)); !slices.Equal(got, []int{200, 409}) {
		t.Fatal(got)
	}
	closed := response[market.Listing](t, author, "GET", path, nil, 200)
	if closed.Revision != 4 || closed.State != "sold" && closed.State != "closed" || len(closed.Actions) != 0 {
		t.Fatal(closed)
	}
	if len(activityFeed(t, reader, "secondhand", false)) != 0 {
		t.Fatal("closed listing in active feed")
	}
	author.request(t, "POST", actions, activityChange("reserve", 4), 409)
	in.CommandID = uuid.New()
	in.PriceFen = 0
	next := response[forum.Reference](t, author, "POST", marketPath, in, 201)
	author.request(t, "POST", marketPath+"/"+next.ID.String()+"/actions", reserve, 409)
	if items := activityFeed(t, author, "secondhand", true); len(items) != 2 || !strings.Contains(items[0].Excerpt, "¥0.00") {
		t.Fatal(items)
	}
}

func TestCampusActivitiesReviewedEvenAfterClosing(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	owner := s.owner(t)
	reviewer := s.withReviewer(t, owner)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	for _, tc := range []struct {
		path, action, text string
		body               any
	}{
		{marketPath, "delist", "¥23.50", s.listing()}, {aidPath, "close", "中庭", s.requestAid()},
	} {
		v := response[forum.Reference](t, author, "POST", tc.path, tc.body, 201)
		path := tc.path + "/" + v.ID.String()
		report := s.report()
		report.ID = v.ID
		filed := response[review.Version](t, reader, "POST", "/api/reports", report, 201)
		casePath := "/api/admin/review/cases/" + filed.ID.String()
		closePost := activityChange(tc.action, 1)
		author.request(t, "POST", path+"/actions", closePost, 200)
		evidence := response[review.Detail](t, owner, "GET", casePath, nil, 200)
		if !strings.Contains(evidence.Body, tc.text) || evidence.CurrentRevision != 1 {
			t.Fatal(evidence)
		}
		withdrawn := response[review.Version](t, owner, "POST", casePath+"/decisions", decision(filed, 1, "withdraw"), 200)
		for _, b := range []browser{author, reader} {
			b.request(t, "GET", path, nil, 404)
			b.request(t, "GET", "/api/threads/"+v.ID.String(), nil, 404)
		}
		author.request(t, "POST", path+"/actions", closePost, 404)
		appeal := review.Appeal{CommandID: uuid.New(), ExpectedRevision: withdrawn.Revision, Reason: "请核对"}
		reopened := response[review.Version](t, author, "POST", "/api/my/cases/"+filed.ID.String()+"/appeals", appeal, 200)
		reviewer.request(t, "POST", casePath+"/decisions", decision(reopened, 2, "restore"), 200)
		restored := response[forum.Thread](t, reader, "GET", "/api/threads/"+v.ID.String(), nil, 200)
		if !restored.Archived || restored.Revision != 3 {
			t.Fatal(restored)
		}
		author.request(t, "POST", path+"/actions", activityChange(tc.action, 2), 409)
		s.exec(t, "UPDATE community.boards SET enabled=false WHERE id=$1", s.data.Board.ID)
		reader.request(t, "GET", path, nil, 404)
		author.request(t, "POST", path+"/actions", closePost, 404)
		s.exec(t, "UPDATE community.boards SET enabled=true WHERE id=$1", s.data.Board.ID)
	}
}
