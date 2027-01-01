package http_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	review "github.com/campusos/CampusOS/internal/domains/moderation/api"
)

func replyText() api.ReplyInput {
	return api.ReplyInput{CommandID: uuid.New(), ThreadRevision: 1, Body: "我也想参加换书。"}
}
func likeTarget(kind string, id uuid.UUID) api.LikeInput {
	return api.LikeInput{CommandID: uuid.New(), TargetKind: kind, TargetID: id, TargetRevision: 1, Active: true}
}
func TestRepliesAndLikes(t *testing.T) {
	t.Parallel()
	s := start(t)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	path := "/api/threads/" + s.data.Shared.ID.String()
	list := path + "/discussion"
	initial := response[api.Discussion](t, reader, "GET", list, nil, 200)
	if initial.AuthorName != s.data.Author.Account.DisplayName || initial.Items == nil || len(initial.Items) != 0 || initial.Like.Active {
		t.Fatal(initial)
	}
	in := replyText()
	sent := response[api.Reference](t, reader, "POST", path+"/replies", in, 201)
	if sent.ID == uuid.Nil || sent != response[api.Reference](t, reader, "POST", path+"/replies", in, 201) {
		t.Fatal(sent)
	}
	in.Body += "！"
	reader.request(t, "POST", path+"/replies", in, 409)
	like := likeTarget("reply", sent.ID)
	first := response[api.Reference](t, author, "PUT", "/api/likes", like, 200)
	if first.Revision != 1 || first != response[api.Reference](t, author, "PUT", "/api/likes", like, 200) {
		t.Fatal(first)
	}
	thread := likeTarget("thread", s.data.Shared.ID)
	other := thread
	other.CommandID = uuid.New()
	if got := simultaneous(t, reader, "PUT", "/api/likes", thread, other); !slices.Equal(got, []int{200, 409}) {
		t.Fatal(got)
	}
	r := response[api.Discussion](t, reader, "GET", list, nil, 200)
	if r.Like.Count != 1 || r.Like.Revision != 1 || !r.Like.Active || len(r.Items) != 1 {
		t.Fatal(r)
	}
	item := r.Items[0]
	if item.ID != sent.ID || !item.Mine || item.DisplayName != s.data.Reader.Account.DisplayName || item.Like.Count != 1 || item.Like.Active {
		t.Fatal(item)
	}
	d := response[api.Discussion](t, author, "GET", list+"?replyId="+sent.ID.String(), nil, 200)
	if len(d.Items) != 1 || d.Items[0].Mine || !d.Items[0].Like.Active || d.Like.Active {
		t.Fatal(d)
	}
	remove := like
	remove.Active = false
	remove.CommandID = uuid.New()
	remove.ExpectedRevision = 1
	if second := response[api.Reference](t, author, "PUT", "/api/likes", remove, 200); second.ID != first.ID || second.Revision != 2 {
		t.Fatal(second)
	}
	author.request(t, "PUT", "/api/likes", like, 200)
	d = response[api.Discussion](t, author, "GET", list, nil, 200)
	if d.Items[0].Like.Active || d.Items[0].Like.Revision != 2 || d.Items[0].Like.Count != 0 {
		t.Fatal(d)
	}
	remove.CommandID = uuid.New()
	author.request(t, "PUT", "/api/likes", remove, 409)
	author.request(t, "GET", list+"?replyId="+uuid.NewString(), nil, 404)
	for range 20 {
		reader.request(t, "POST", path+"/replies", replyText(), 201)
	}
	d = response[api.Discussion](t, reader, "GET", list, nil, 200)
	if len(d.Items) != 20 || d.NextCursor == "" {
		t.Fatal("missing second page")
	}
	page := response[api.Discussion](t, reader, "GET", list+"?cursor="+d.NextCursor, nil, 200)
	if len(page.Items) != 1 || page.NextCursor != "" || page.Items[0].ID != sent.ID {
		t.Fatal(page)
	}
	author.request(t, "GET", list+"?cursor="+d.NextCursor, nil, 400)
}

func TestReplyAndParentVisibility(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	path := "/api/threads/" + s.data.Shared.ID.String()
	for _, b := range []browser{author, reader} {
		private := "/api/threads/" + s.data.Private.ID.String()
		b.request(t, "GET", private+"/discussion", nil, 404)
		b.request(t, "POST", private+"/replies", replyText(), 404)
		b.request(t, "PUT", "/api/likes", likeTarget("thread", s.data.Private.ID), 404)
	}
	in := replyText()
	sent := response[api.Reference](t, reader, "POST", path+"/replies", in, 201)
	complaint := s.report()
	complaint.Target = review.Target{Kind: "reply", ID: sent.ID, Revision: 1}
	v := response[review.Version](t, author, "POST", "/api/reports", complaint, 201)
	reviewPath := "/api/admin/review/cases/" + v.ID.String()
	if evidence := response[review.Detail](t, owner, "GET", reviewPath, nil, 200); evidence.Body != in.Body {
		t.Fatal(evidence)
	}
	owner.request(t, "POST", reviewPath+"/decisions", decision(v, 1, "withdraw"), 200)
	raw, _ := reader.request(t, "GET", path+"/discussion", nil, 200)
	if bytes.Contains(raw, []byte(in.Body)) {
		t.Fatal("withdrawn reply in list")
	}
	author.request(t, "GET", path+"/discussion?replyId="+sent.ID.String(), nil, 404)
	author.request(t, "PUT", "/api/likes", likeTarget("reply", sent.ID), 404)
	reader.request(t, "GET", path, nil, 200)
	second := response[api.Reference](t, reader, "POST", path+"/replies", replyText(), 201)
	parent := response[review.Version](t, reader, "POST", "/api/reports", s.report(), 201)
	owner.request(t, "POST", "/api/admin/review/cases/"+parent.ID.String()+"/decisions", decision(parent, 1, "withdraw"), 200)
	reader.request(t, "GET", path+"/discussion", nil, 404)
	reader.request(t, "POST", path+"/replies", in, 404)
	author.request(t, "GET", path+"/discussion?replyId="+second.ID.String(), nil, 404)
	author.request(t, "PUT", "/api/likes", likeTarget("reply", second.ID), 404)
}

func TestReplyInputAndAtomicity(t *testing.T) {
	t.Parallel()
	s := start(t)
	b := s.signedIn(t, s.data.Reader)
	path := "/api/threads/" + s.data.Shared.ID.String() + "/replies"
	in := replyText()
	in.Body = strings.Repeat("界", 5001)
	b.request(t, "POST", path, in, 400)
	in.Body = " \n "
	b.request(t, "POST", path, in, 400)
	in = replyText()
	in.ThreadRevision = 2
	b.request(t, "POST", path, in, 409)
	in.ThreadRevision = 1
	s.exec(t, "ALTER TABLE events.outbox ADD CONSTRAINT reject_replies CHECK (name <> 'community.reply.published')")
	b.request(t, "POST", path, in, 503)
	var count int
	if err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM community.replies").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	s.exec(t, "ALTER TABLE events.outbox DROP CONSTRAINT reject_replies")
	b.request(t, "POST", path, in, 201)
}
