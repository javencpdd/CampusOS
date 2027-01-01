package http_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/google/uuid"
)

const (
	campusPosts = personalBase + "/campus/posts"
	myPosts     = personalBase + "/me/posts"
)

func boardGrant(s instance, scopes ...string) api.Authorization {
	auth := access(scopes...)
	auth.Resources.Boards.IDs = []uuid.UUID{s.data.Board.ID}
	auth.Resources.CreatePosts = auth.Has(api.MineWrite)
	return auth
}

func TestPersonalPostWrites(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	configurePersonal(t, s.owner(t), true)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	auth := boardGrant(s, api.CampusRead, api.MineRead, api.MineWrite)
	_, d := personalDevice(t, author, s.data.Author, auth)
	_, combined := d.exchange(t, auth)
	_, writer := d.exchange(t, boardGrant(s, api.MineWrite))
	_, campus := d.exchange(t, boardGrant(s, api.CampusRead))
	_, own := d.exchange(t, boardGrant(s, api.MineRead))
	_, rd := personalDevice(t, reader, s.data.Reader, auth)
	_, other := rd.exchange(t, auth)
	in := forum.PersonalPost{CommandID: uuid.New(), BoardID: s.data.Board.ID, Title: " 自习时间 ", Body: "只看自己的笔记", Tags: []string{"ＡＩ", "ai", "考研"}, Visibility: forum.Owner}
	campus.request(t, "POST", myPosts, in, 403)
	noCreate := boardGrant(s, api.MineWrite)
	noCreate.Resources.CreatePosts = false
	_, editor := d.exchange(t, noCreate)
	editor.request(t, "POST", myPosts, in, 403)
	created := personalResponse[forum.Reference](t, writer, "POST", myPosts, in, 201)
	if personalResponse[forum.Reference](t, writer, "POST", myPosts, in, 201) != created {
		t.Fatal("lost receipt")
	}
	in.Title = "别的标题"
	writer.request(t, "POST", myPosts, in, 409)
	// The same UUID is independent under a different grant.
	separate := personalResponse[forum.Reference](t, combined, "POST", myPosts, in, 201)
	if separate.ID == created.ID {
		t.Fatal("receipt escaped grant")
	}
	path := myPosts + "/" + created.ID.String()
	campusPath := campusPosts + "/" + created.ID.String()
	own.request(t, "GET", campusPath, nil, 403)
	writer.request(t, "GET", path, nil, 403)
	campus.request(t, "GET", path, nil, 403)
	campus.request(t, "GET", campusPath, nil, 404)
	other.request(t, "GET", path, nil, 404)
	view := personalResponse[forum.PostDetail](t, own, "GET", path, nil, 200)
	if view.Title != "自习时间" || view.Body != in.Body || view.Link != "/threads/"+created.ID.String() || !slices.Equal(view.Tags, []string{"AI", "考研"}) {
		t.Fatal("missing tags or private content")
	}
	list := personalResponse[forum.PostPage](t, own, "GET", myPosts+"?tag=ai&limit=1", nil, 200)
	if len(list.Items) != 1 || list.NextCursor == "" {
		t.Fatal("missing own page")
	}
	more := personalResponse[forum.PostPage](t, own, "GET", myPosts+"?tag=ＡＩ&limit=1&cursor="+list.NextCursor, nil, 200)
	if len(more.Items) != 1 || more.Items[0].ID == list.Items[0].ID || more.NextCursor != "" {
		t.Fatal("incorrect next page")
	}
	combined.request(t, "GET", myPosts+"?tag=ai&limit=1&cursor="+list.NextCursor, nil, 400)
	tags := personalResponse[forum.TagPage](t, campus, "GET", personalBase+"/tags", nil, 200)
	if len(tags.Items) != 0 {
		t.Fatal("private tag disclosed")
	}
	boards := personalResponse[forum.BoardPage](t, writer, "GET", personalBase+"/boards", nil, 200)
	if len(boards.Items) != 1 || boards.Items[0].ID != in.BoardID {
		t.Fatal("bad selection")
	}
	title := "新时间"
	patch := forum.EditPost{CommandID: uuid.New(), ExpectedRevision: 1, Title: &title}
	other.request(t, "PATCH", path, patch, 404)
	own.request(t, "PATCH", path, patch, 403)
	for _, key := range []string{"body", "author", "boardId", "visibility", "kind", "title", "tags"} {
		raw := map[string]any{"title": "post", "expectedRevision": 1, "commandId": uuid.New(), key: nil}
		writer.request(t, "PATCH", path, raw, 400)
	}
	m := personalResponse[forum.Reference](t, editor, "PATCH", path, patch, 200)
	if m.Revision != 2 || personalResponse[forum.Reference](t, editor, "PATCH", path, patch, 200) != m {
		t.Fatal("edit replay")
	}
	patch.CommandID = uuid.New()
	writer.request(t, "PATCH", path, patch, 409)
	webPath := "/api/threads/" + created.ID.String()
	web := response[forum.Thread](t, author, "GET", webPath, nil, 200)
	if web.Title != title || !slices.Equal(web.Tags, view.Tags) || web.Body != in.Body {
		t.Fatal("patch replaced absent fields")
	}
	empty := []string{}
	patch = forum.EditPost{CommandID: uuid.New(), ExpectedRevision: 2, Tags: &empty}
	reader.request(t, "PATCH", webPath, patch, 404)
	author.request(t, "PATCH", webPath, patch, 200)
	if got := personalResponse[forum.PostDetail](t, own, "GET", path, nil, 200); len(got.Tags) != 0 || got.Revision != 3 {
		t.Fatal("tags not cleared")
	}
	patch.ExpectedRevision = 3
	patch.CommandID = uuid.New()
	patch.Title = &title
	alternative := patch
	alternative.CommandID = uuid.New()
	if got := simultaneous(t, author, "PATCH", webPath, patch, alternative); !slices.Equal(got, []int{200, 409}) {
		t.Fatal(got)
	}
	in.CommandID = uuid.New()
	in.BoardID = uuid.New()
	writer.request(t, "POST", myPosts, in, 404)
	in.BoardID = s.data.Board.ID
	in.Tags = []string{"a", "b", "c", "d", "e", "f"}
	writer.request(t, "POST", myPosts, in, 400)
	s.exec(t, `UPDATE community.threads SET status='withdrawn' WHERE id=$1`, created.ID)
	own.request(t, "GET", path, nil, 404)
	writer.request(t, "PATCH", path, patch, 404)
	s.exec(t, `UPDATE community.boards SET enabled=false WHERE id=$1`, s.data.Board.ID)
	own.request(t, "GET", myPosts+"/"+separate.ID.String(), nil, 404)
	writer.request(t, "POST", myPosts, forum.PersonalPost{CommandID: uuid.New(), BoardID: s.data.Board.ID, Title: "x", Body: "y", Tags: []string{}, Visibility: forum.Members}, 404)
}

func TestPersonalKeywordAndTagSearch(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	configurePersonal(t, s.owner(t), true)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	auth := boardGrant(s, api.CampusRead)
	_, device := personalDevice(t, reader, s.data.Reader, auth)
	_, c := device.exchange(t, auth)
	in := forum.NewThread{Title: "考试周", Body: "学校自习室开放时间", BoardID: s.data.Board.ID, Visibility: forum.Members, Tags: []string{"考研", "Open"}}
	var ids []uuid.UUID
	for i := 0; i < 4; i++ {
		in.CommandID = uuid.New()
		in.Title = fmt.Sprintf("考试周 %d", i)
		ids = append(ids, response[forum.Reference](t, author, "POST", "/api/threads", in, 201).ID)
	}
	s.drainIndex(t)
	page := func(query string) forum.PostPage {
		return personalResponse[forum.PostPage](t, c, "GET", campusPosts+"?"+query, nil, 200)
	}
	for _, q := range []string{"tag=open", "q=自习室", "q=自习室&tag=考研&boardId=" + s.data.Board.ID.String()} {
		if len(page(q).Items) != 4 {
			t.Fatal("missing results")
		}
	}
	if len(page("q=自习室&tag=不存在").Items) != 0 {
		t.Fatal("union instead of intersection")
	}
	filtered := response[forum.ThreadPage](t, reader, "GET", "/api/threads?tag=open", nil, 200)
	if len(filtered.Items) != 4 || len(filtered.Items[0].Tags) != 2 {
		t.Fatal("web tags not synchronized")
	}
	tags := personalResponse[forum.TagPage](t, c, "GET", personalBase+"/tags?limit=1", nil, 200)
	if len(tags.Items) != 1 || tags.NextCursor == "" {
		t.Fatal("missing tag cursor")
	}
	c.request(t, "GET", personalBase+"/tags?limit=1&cursor="+tags.NextCursor, nil, 200)
	// 260 stale index positions hide every match in the initial scan budget.
	s.exec(t, `INSERT INTO knowledge.search_items(kind,source_id,revision,scope_id,scope_revision,source_time,terms)
 SELECT 'thread',gen_random_uuid(),1,scope_id,scope_revision,now()+g*interval '1 second',terms
 FROM knowledge.search_items CROSS JOIN generate_series(1,260) g WHERE source_id=$1`, ids[0])
	q := "q=" + url.QueryEscape("自习室") + "&tag=open&limit=2"
	before := page(q)
	if len(before.Items) != 0 || before.NextCursor == "" {
		t.Fatal("missing continuation for stale batch")
	}
	c.request(t, "GET", campusPosts+"?q=自习室&tag=新&limit=2&cursor="+before.NextCursor, nil, 400)
	first := page(q + "&cursor=" + before.NextCursor)
	if len(first.Items) != 2 || first.NextCursor == "" {
		t.Fatal("pages discarded")
	}
	last := page(q + "&cursor=" + first.NextCursor)
	if len(last.Items) != 2 || last.NextCursor != "" {
		t.Fatal("page lost")
	}
	seen := map[uuid.UUID]bool{}
	for _, v := range append(first.Items, last.Items...) {
		if seen[v.ID] || !slices.Contains(ids, v.ID) {
			t.Fatal("incorrect result")
		}
		seen[v.ID] = true
	}
	s.exec(t, `UPDATE community.threads SET status='withdrawn' WHERE id=$1`, ids[0])
	s.exec(t, `UPDATE community.threads SET kind='secondhand',archived=true WHERE id=$1`, ids[1])
	s.exec(t, `UPDATE community.threads SET revision=revision+1 WHERE id=$1`, ids[2])
	fresh := page(q + "&cursor=" + before.NextCursor)
	if len(fresh.Items) != 1 || fresh.Items[0].ID != ids[3] {
		t.Fatal("outdated index entries disclosed")
	}
	c.request(t, "GET", campusPosts+"/"+ids[0].String(), nil, 404)
	c.request(t, "GET", campusPosts+"/"+ids[1].String(), nil, 404)
	c.request(t, "GET", campusPosts+"?boardId="+uuid.NewString(), nil, 404)
	for _, query := range []string{"q=单", "q=ab&q=cd", "area=material", "limit=51", "cursor=broken"} {
		c.request(t, "GET", campusPosts+"?"+query, nil, 400)
	}
}
