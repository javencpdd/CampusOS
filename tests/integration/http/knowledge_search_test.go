package http_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	review "github.com/campusos/CampusOS/internal/domains/moderation/api"
)

const memberSearch = libraryUser + "/search"
const openCitation = libraryUser + "/resolve"

func searchFor(t *testing.T, b browser, area, q string) []api.Hit {
	t.Helper()
	return response[api.Results](t, b, "POST", memberSearch, api.Search{Query: q, Area: area}, 200).Items
}

func TestKnowledgeStaleIndexAndCitations(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	guest := newBrowser(t, s.root)
	reader := s.signedIn(t, s.data.Reader)
	author := s.signedIn(t, s.data.Author)
	owner := s.owner(t)
	c := response[api.Reference](t, owner, "POST", collections, grouping("public"), 201)
	v := response[api.Reference](t, owner, "POST", materials, release(c), 201)
	s.drainIndex(t)
	find := api.Search{Query: "图书馆", Area: "all"}
	guest.request(t, "POST", memberSearch, find, 401)
	owner.request(t, "POST", memberSearch, find, 401)
	guest.request(t, "POST", libraryPublic+"/search", find, 400)
	find.Area = "material"
	public := response[api.Results](t, guest, "POST", libraryPublic+"/search", find, 200)
	if len(public.Items) != 1 || public.Items[0].Source.ID != v.ID {
		t.Fatal(public)
	}
	ref := public.Items[0].Source
	guest.request(t, "POST", libraryPublic+"/resolve", ref, 200)
	both := searchFor(t, reader, "all", "图书馆")
	posts := searchFor(t, reader, "thread", " 图书馆 ")
	if len(both) != 2 || len(posts) != 1 || posts[0].Source.ID != s.data.Shared.ID || !strings.Contains(posts[0].Summary, "南门") {
		t.Fatal(both, posts)
	}
	thread := posts[0].Source
	reader.request(t, "POST", openCitation, thread, 200)
	guest.request(t, "POST", libraryPublic+"/resolve", thread, 404)
	fake := thread
	fake.ID = s.data.Private.ID
	author.request(t, "POST", openCitation, fake, 404)
	if got := searchFor(t, author, "all", "自己可见"); got == nil || len(got) != 0 {
		t.Fatal("private thread indexed", got)
	}

	// No consumer runs during or after the changes below.
	report := response[review.Version](t, reader, "POST", "/api/reports", s.report(), 201)
	owner.request(t, "POST", "/api/admin/review/cases/"+report.ID.String()+"/decisions", decision(report, 1, "withdraw"), 200)
	reader.request(t, "POST", openCitation, thread, 404)
	if hits := searchFor(t, reader, "thread", "南门"); len(hits) != 0 {
		t.Fatal(hits)
	}
	s.indexed(t, "thread", 1)
	// Stop sharing a public collection without changing its edition.
	limited := grouping("selected", s.data.Reader.Account.ID)
	limited.Change = libraryChange(1)
	c = response[api.Reference](t, owner, "PUT", collections+"/"+c.ID.String(), limited, 200)
	for _, b := range []browser{reader, author} {
		b.request(t, "POST", openCitation, ref, 404)
	}
	guest.request(t, "POST", libraryPublic+"/resolve", ref, 404)
	raw, _ := guest.request(t, "POST", libraryPublic+"/search", find, 200)
	if !bytes.Equal(bytes.TrimSpace(raw), []byte(`{"items":[]}`)) {
		t.Fatal(string(raw))
	}
	if hits := searchFor(t, reader, "all", "图书馆"); len(hits) != 0 {
		t.Fatal(hits)
	}
	s.drainIndex(t)
	s.indexed(t, "thread", 0)
	visible := searchFor(t, reader, "material", "图书馆")
	if len(visible) != 1 || visible[0].Source.ScopeRevision != 2 {
		t.Fatal(visible)
	}
	updated := visible[0].Source
	author.request(t, "POST", openCitation, updated, 404)
	if got := searchFor(t, author, "all", "图书馆"); len(got) != 0 {
		t.Fatal(got)
	}
	reader.request(t, "POST", openCitation, updated, 200)
	in := release(c)
	in.Change = libraryChange(1)
	in.Title = "申请座位"
	in.Origin = "服务台"
	in.Body = "预约入馆"
	path := materials + "/" + v.ID.String()
	owner.request(t, "PUT", path, in, 200)
	reader.request(t, "POST", openCitation, updated, 404)
	if hits := searchFor(t, reader, "all", "图书馆"); len(hits) != 0 {
		t.Fatal("stale source", hits)
	}
	s.drainIndex(t)
	latest := searchFor(t, reader, "material", "预约")
	if len(latest) != 1 || latest[0].Source.Revision != 2 {
		t.Fatal(latest)
	}
	owner.request(t, "POST", path+"/withdraw", api.Withdraw{Change: libraryChange(2), Collection: c}, 200)
	if hits := searchFor(t, reader, "material", "预约"); len(hits) != 0 {
		t.Fatal(hits)
	}
	reader.request(t, "POST", openCitation, latest[0].Source, 404)
}

func TestKnowledgeSearchPagingAndScope(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	reader := s.signedIn(t, s.data.Reader)
	author := s.signedIn(t, s.data.Author)
	owner := s.owner(t)
	query := api.Search{Query: "LAB 期末", Area: "thread"}
	for i := range 45 {
		in := s.thread()
		in.Body = fmt.Sprintf("课程实验室 Lab  \n期末资料 %02d", i)
		author.request(t, "POST", "/api/threads", in, 201)
	}
	// Many false positives must not hide the real items on later pages.
	for range 35 {
		in := s.thread()
		in.Title = "lab 期中与期末"
		author.request(t, "POST", "/api/threads", in, 201)
	}
	s.drainIndex(t)
	first := response[api.Results](t, reader, "POST", memberSearch, query, 200)
	if len(first.Items) != 20 || first.NextCursor == "" {
		t.Fatal("bad first page", len(first.Items))
	}
	query.Cursor = first.NextCursor
	author.request(t, "POST", memberSearch, query, 400)
	wrong := query
	wrong.Query = "其他"
	reader.request(t, "POST", memberSearch, wrong, 400)
	wrong = query
	wrong.Area = "all"
	reader.request(t, "POST", memberSearch, wrong, 400)
	second := response[api.Results](t, reader, "POST", memberSearch, query, 200)
	if len(second.Items) != 20 || second.NextCursor == "" {
		t.Fatal(len(second.Items))
	}
	query.Cursor = second.NextCursor
	third := response[api.Results](t, reader, "POST", memberSearch, query, 200)
	if len(third.Items) != 5 || third.NextCursor != "" {
		t.Fatal(len(third.Items))
	}
	ids := map[uuid.UUID]bool{}
	for _, page := range []api.Results{first, second, third} {
		for _, hit := range page.Items {
			if ids[hit.Source.ID] || !strings.Contains(hit.Summary, "Lab 期末") {
				t.Fatal(hit)
			}
			ids[hit.Source.ID] = true
		}
	}
	edit := forum.EditBoard{CommandID: uuid.New(), ExpectedRevision: 1, Name: "活动", Enabled: false}
	board := "/api/admin/boards/" + s.data.Board.ID.String()
	owner.request(t, "PUT", board, edit, 200)
	if got := searchFor(t, reader, "thread", "期末"); len(got) != 0 {
		t.Fatal("disabled board")
	}
	reader.request(t, "POST", openCitation, first.Items[0].Source, 404)
	edit.Enabled = true
	edit.CommandID = uuid.New()
	edit.ExpectedRevision = 2
	owner.request(t, "PUT", board, edit, 200)
	reader.request(t, "POST", openCitation, first.Items[0].Source, 404)
	if got := searchFor(t, reader, "thread", "期末"); len(got) != 0 {
		t.Fatal("stale scope")
	}
	s.drainIndex(t)
	if got := searchFor(t, reader, "thread", "期末"); len(got) != 20 || got[0].Source.ScopeRevision != 3 {
		t.Fatal("missing current scope")
	}
}
