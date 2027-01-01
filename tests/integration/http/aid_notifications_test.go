package http_test

import (
	"bytes"
	"testing"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	review "github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/domains/notifications/api"
)

func TestMutualAidUpdateAudienceAndVersion(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	other := s.thirdUser(t)
	in := s.requestAid()
	v := response[forum.Reference](t, author, "POST", aidPath, in, 201)
	actions := aidPath + "/" + v.ID.String() + "/actions"
	check := func(b browser, state string) {
		t.Helper()
		row := notices(t, b, 1)[0]
		if row.Kind != "aid" || row.State != state || row.ThreadID != v.ID.String() || row.Title != in.Title || row.ReplyID != "" {
			t.Fatal(row)
		}
		raw, _ := b.request(t, "GET", inbox, nil, 200)
		for _, prevent := range []string{in.Body, in.Location, s.data.Reader.Account.DisplayName, s.data.Author.Account.ID.String(), "另一位同学"} {
			if bytes.Contains(raw, []byte(prevent)) {
				t.Fatal("notice includes body or identity")
			}
		}
	}
	reader.request(t, "POST", actions, activityChange("accept", 1), 200)
	s.drainInbox(t)
	check(author, "in_progress")
	notices(t, reader, 0)
	notices(t, other, 0)
	author.request(t, "POST", actions, activityChange("release", 2), 200)
	notices(t, author, 0)
	s.drainInbox(t)
	check(reader, "open")
	other.request(t, "POST", actions, activityChange("accept", 3), 200)
	other.request(t, "POST", actions, activityChange("release", 4), 200)
	s.drainInbox(t)
	check(author, "open")
	notices(t, reader, 0)
	notices(t, other, 0)
	reader.request(t, "POST", actions, activityChange("accept", 5), 200)
	author.request(t, "POST", actions, activityChange("resolve", 6), 200)
	s.drainInbox(t)
	check(reader, "resolved")
	notices(t, author, 0)
	s.exec(t, "UPDATE events.deliveries SET state='ready',completed_at=NULL,available_at=now() WHERE consumer='notifications'")
	s.drainInbox(t)
	check(reader, "resolved")
	notices(t, author, 0)
	s.exec(t, "UPDATE community.boards SET enabled=false WHERE id=$1", s.data.Board.ID)
	notices(t, reader, 0)
	s.exec(t, "UPDATE community.boards SET enabled=true WHERE id=$1", s.data.Board.ID)
	check(reader, "resolved")
}

func TestMutualAidPausedDeliveryAndRevocation(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	owner := s.owner(t)
	reviewer := s.withReviewer(t, owner)
	v := response[forum.Reference](t, author, "POST", aidPath, s.requestAid(), 201)
	actions := aidPath + "/" + v.ID.String() + "/actions"
	reader.request(t, "POST", actions, activityChange("accept", 1), 200)
	input := s.report()
	input.ID = v.ID
	r := response[review.Version](t, reader, "POST", "/api/reports", input, 201)
	decisions := "/api/admin/review/cases/" + r.ID.String() + "/decisions"
	withdrawn := response[review.Version](t, owner, "POST", decisions, decision(r, 1, "withdraw"), 200)
	s.drainInbox(t)
	if got := notices(t, author, 1)[0]; got.Kind != "decision" {
		t.Fatal(got)
	}
	approved := response[review.Version](t, author, "POST", "/api/my/cases/"+r.ID.String()+"/appeals", review.Appeal{CommandID: uuid.New(), ExpectedRevision: withdrawn.Revision, Reason: "已核实"}, 200)
	reviewer.request(t, "POST", decisions, decision(approved, 2, "restore"), 200)
	s.exec(t, "UPDATE events.deliveries SET state='ready',completed_at=NULL,available_at=now() WHERE consumer='notifications'")
	s.drainInbox(t)
	if got := notices(t, author, 1)[0]; got.Kind != "decision" || got.State != "restored" {
		t.Fatal(got)
	}
	release := activityChange("release", 2)
	reader.request(t, "POST", actions, release, 409)
	release.ThreadRevision = 3
	reader.request(t, "POST", actions, release, 200)
	s.drainInbox(t)
	if got := notices(t, author, 2)[0]; got.Kind != "aid" || got.State != "open" {
		t.Fatal(got)
	}
}

func TestMutualAidPreferences(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	if !response[api.Preferences](t, author, "GET", preferences, nil, 200).Aid {
		t.Fatal("missing default")
	}
	pref := api.Update{CommandID: uuid.New(), Replies: true, Likes: true, Aid: false}
	if response[api.Preferences](t, author, "PUT", preferences, pref, 200).Aid {
		t.Fatal("mute failed")
	}
	v := response[forum.Reference](t, author, "POST", aidPath, s.requestAid(), 201)
	actions := aidPath + "/" + v.ID.String() + "/actions"
	reader.request(t, "POST", actions, activityChange("accept", 1), 200)
	s.drainInbox(t)
	notices(t, author, 0)
	pref.Aid, pref.CommandID, pref.ExpectedRevision = true, uuid.New(), 1
	author.request(t, "PUT", preferences, pref, 200)
	reader.request(t, "POST", actions, activityChange("release", 2), 200)
	s.drainInbox(t)
	notices(t, author, 1)
}
