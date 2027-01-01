package http_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/domains/community"
	content "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/identity"
	"github.com/campusos/CampusOS/internal/domains/moderation"
	review "github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/domains/mutualaid"
	"github.com/campusos/CampusOS/internal/domains/notifications"
	"github.com/campusos/CampusOS/internal/domains/notifications/api"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
)

const inbox = "/api/notifications"
const preferences = inbox + "/preferences"

func pause(c *config.Config) { c.DisableWorkers = true }
func (s instance) drainInbox(t *testing.T) {
	t.Helper()
	d := db.New(s.pool)
	users := identity.New(d)
	w := notifications.New(d, users, community.New(d, users), moderation.New(d), mutualaid.New(d, users)).Worker()
	for range 100 {
		err := w.Once(t.Context())
		if errors.Is(err, events.ErrEmpty) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("unbounded notifications")
}
func notices(t *testing.T, b browser, want int) []api.Item {
	t.Helper()
	got := response[api.Page](t, b, "GET", inbox, nil, 200)
	if len(got.Items) != want || got.Items == nil || got.NextCursor != "" {
		t.Fatal(got)
	}
	return got.Items
}

func TestNotificationsReadAndRevalidation(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	newBrowser(t, s.root).request(t, "GET", inbox, nil, 401)
	path := "/api/threads/" + s.data.Shared.ID.String() + "/replies"
	id := response[content.Reference](t, reader, "POST", path, replyText(), 201).ID
	author.request(t, "POST", path, replyText(), 201)
	like := likeTarget("reply", id)
	author.request(t, "PUT", "/api/likes", like, 200)
	reader.request(t, "PUT", "/api/likes", likeTarget("thread", s.data.Shared.ID), 200)
	notices(t, author, 0)
	s.drainInbox(t)
	rows := notices(t, author, 2)
	if rows[0].Kind != "like" || rows[1].Kind != "reply" || rows[1].ThreadID != s.data.Shared.ID.String() || rows[1].ReplyID != id.String() || rows[1].Title == "" || rows[1].Read {
		t.Fatal(rows)
	}
	if v := notices(t, reader, 1)[0]; v.Kind != "like" || v.ReplyID != id.String() {
		t.Fatal(v)
	}
	mark := inbox + "/" + rows[1].ID.String() + "/read"
	reader.request(t, "PUT", mark, nil, 404)
	for range 2 {
		author.request(t, "PUT", mark, nil, 204)
	}
	if !notices(t, author, 2)[1].Read {
		t.Fatal("read state lost")
	}
	unread := response[api.Page](t, author, "GET", inbox+"?view=unread", nil, 200)
	if len(unread.Items) != 1 || unread.Items[0].ID != rows[0].ID {
		t.Fatal(unread)
	}
	// Simulate duplicate transport of old events. A successful recipient
	// cannot receive a duplicate or have the read date reset.
	s.exec(t, "UPDATE events.deliveries SET state='ready',completed_at=NULL,available_at=now() WHERE consumer='notifications'")
	s.drainInbox(t)
	if !notices(t, author, 2)[1].Read {
		t.Fatal("duplicate effect")
	}
	like.CommandID = uuid.New()
	like.ExpectedRevision = 1
	like.Active = false
	author.request(t, "PUT", "/api/likes", like, 200)
	notices(t, reader, 0)
	owner := s.owner(t)
	// Queue another reply, withdraw the parent before the consumer resumes.
	reader.request(t, "POST", path, replyText(), 201)
	v := response[review.Version](t, reader, "POST", "/api/reports", s.report(), 201)
	decisionPath := "/api/admin/review/cases/" + v.ID.String() + "/decisions"
	withdrawn := response[review.Version](t, owner, "POST", decisionPath, decision(v, 1, "withdraw"), 200)
	notices(t, author, 0)
	notices(t, reader, 0)
	s.drainInbox(t)
	for kind, b := range map[string]browser{"decision": author, "report": reader} {
		row := notices(t, b, 1)[0]
		if row.State != "withdrawn" || row.Kind != kind || row.ThreadID != "" || row.Title != "" {
			t.Fatal(row)
		}
		raw, _ := b.request(t, "GET", inbox, nil, 200)
		for _, private := range []string{rows[1].Title, replyText().Body, s.report().Reason, v.ID.String(), s.data.Reader.Account.ID.String()} {
			if bytes.Contains(raw, []byte(private)) {
				t.Fatal("case metadata exposed")
			}
		}
	}
	author.request(t, "POST", "/api/my/cases/"+v.ID.String()+"/appeals", review.Appeal{CommandID: uuid.New(), ExpectedRevision: withdrawn.Revision, Reason: "请复核"}, 200)
	notices(t, author, 0)
	notices(t, reader, 0)
}

func TestNotificationsPreferencesAndConcurrentChanges(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	initial := response[api.Preferences](t, author, "GET", preferences, nil, 200)
	if !initial.Likes || !initial.Replies || initial.Revision != 0 {
		t.Fatal(initial)
	}
	mute := api.Update{CommandID: uuid.New()}
	if !slices.Equal(simultaneous(t, author, "PUT", preferences, mute, mute), []int{200, 200}) {
		t.Fatal("preference replay")
	}
	after := response[api.Preferences](t, author, "PUT", preferences, mute, 200)
	if after.Revision != 1 || after.Replies || after.Likes {
		t.Fatal(after)
	}
	mute.Replies = true
	author.request(t, "PUT", preferences, mute, 409)
	mute.CommandID = uuid.New()
	author.request(t, "PUT", preferences, mute, 409)
	if independent := response[api.Preferences](t, reader, "GET", preferences, nil, 200); independent != initial {
		t.Fatal(independent)
	}
	path := "/api/threads/" + s.data.Shared.ID.String() + "/replies"
	reader.request(t, "POST", path, replyText(), 201)
	reader.request(t, "PUT", "/api/likes", likeTarget("thread", s.data.Shared.ID), 200)
	s.drainInbox(t)
	notices(t, author, 0)
	mute.ExpectedRevision = 1
	other := mute
	other.CommandID = uuid.New()
	if got := simultaneous(t, author, "PUT", preferences, mute, other); !slices.Equal(got, []int{200, 409}) {
		t.Fatal(got)
	}
	reader.request(t, "POST", path, replyText(), 201)
	s.drainInbox(t)
	if got := notices(t, author, 1)[0]; got.Kind != "reply" {
		t.Fatal(got)
	}
	v := response[review.Version](t, reader, "POST", "/api/reports", s.report(), 201)
	s.owner(t).request(t, "POST", "/api/admin/review/cases/"+v.ID.String()+"/decisions", decision(v, 1, "withdraw"), 200)
	s.drainInbox(t)
	if got := notices(t, author, 1)[0]; got.Kind != "decision" {
		t.Fatal(got)
	}
}
func TestNotificationsCursorOverHiddenPage(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	reader.request(t, "POST", "/api/threads/"+s.data.Shared.ID.String()+"/replies", replyText(), 201)
	s.drainInbox(t)
	s.exec(t, `INSERT INTO notifications.inbox(recipient_id,event_id,kind,resource_id,resource_revision,occurred_at)
 SELECT $1,gen_random_uuid(),'reply',gen_random_uuid(),1,now() FROM generate_series(1,20)`, s.data.Author.Account.ID)
	p := response[api.Page](t, author, "GET", inbox, nil, 200)
	if len(p.Items) != 0 || p.NextCursor == "" {
		t.Fatal(p)
	}
	next := inbox + "?cursor=" + p.NextCursor
	reader.request(t, "GET", next, nil, 400)
	author.request(t, "GET", next+"&view=unread", nil, 400)
	author.request(t, "GET", inbox+"?view=other", nil, 400)
	last := response[api.Page](t, author, "GET", next, nil, 200)
	if len(last.Items) != 1 || last.NextCursor != "" {
		t.Fatal(last)
	}
}

func TestNotificationsServiceResumesBacklog(t *testing.T) {
	t.Parallel()
	var cfg config.Config
	s := startConfigured(t, func(c *config.Config) { cfg = *c; pause(c) })
	reader := s.signedIn(t, s.data.Reader)
	author := s.signedIn(t, s.data.Author)
	reader.request(t, "POST", "/api/threads/"+s.data.Shared.ID.String()+"/replies", replyText(), 201)
	notices(t, author, 0)
	cfg.DisableWorkers = false
	srv, err := app.Start(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := srv.Stop(); err != nil {
			t.Error(err)
		}
	}()
	for limit := time.Now().Add(10 * time.Second); time.Now().Before(limit); {
		page := response[api.Page](t, author, "GET", inbox, nil, 200)
		if len(page.Items) == 1 {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("consumer never resumed")
}
