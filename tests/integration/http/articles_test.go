package http_test

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	review "github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/domains/publishing/api"
)

const articles = "/api/articles"

func (s instance) article(f assets.Version) api.Create {
	return api.Create{CommandID: uuid.New(), BoardID: s.data.Board.ID, Visibility: "members", Manuscript: api.Manuscript{
		Title: "读书分享",
		Blocks: []api.Block{
			{Kind: "heading", Spans: []api.Span{{Text: "交换日"}}},
			{Kind: "paragraph", Spans: []api.Span{{Text: "请带一本书，", Bold: true}, {Text: "报名", Link: "https://example.org/book"}}},
		},
		Files: []api.Selection{{ObjectID: f.ID.String(), ObjectRevision: f.Revision, Caption: "说明"}},
	}}
}
func articlePath(id uuid.UUID) string { return articles + "/" + id.String() }
func articleView(v api.Version) string {
	return fmt.Sprintf("%s?revision=%d", articlePath(v.ID), v.Revision)
}
func attachment(v api.Version, id uuid.UUID) string {
	return fmt.Sprintf("%s/files/%s?revision=%d", articlePath(v.ID), id, v.Revision)
}

func TestArticlesVisibilityAndReview(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	owner := s.owner(t)
	reviewer := s.withReviewer(t, owner)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	another := s.thirdUser(t)
	data := []byte("original notes")
	file := author.saveFile(t, "授课.txt", data)
	input := s.article(file)
	v := response[api.Version](t, author, "POST", articles, input, 201)
	if v.ID == uuid.Nil || v.Revision != 1 || v != response[api.Version](t, author, "POST", articles, input, 201) {
		t.Fatal(v)
	}
	thread := response[forum.Thread](t, reader, "GET", "/api/threads/"+v.ID.String(), nil, 200)
	if thread.Kind != "article" || !strings.Contains(thread.Body, "<https://example.org/book>") {
		t.Fatal(thread)
	}
	view := response[api.Article](t, reader, "GET", articleView(v), nil, 200)
	if len(view.Files) != 1 || len(view.Blocks) != 2 || !view.Blocks[1].Spans[0].Bold || view.Files[0].ID == file.ID || view.Files[0].Name != "授课.txt" {
		t.Fatal(view)
	}
	raw, _ := reader.request(t, "GET", articleView(v), nil, 200)
	if bytes.Contains(raw, []byte(file.ID.String())) {
		t.Fatal("private object ID exposed")
	}
	path := attachment(v, view.Files[0].ID)
	reader.request(t, "GET", filePath(file.ID), nil, 404)
	if got, _ := reader.request(t, "GET", path, nil, 200); !bytes.Equal(data, got) {
		t.Fatal("wrong original")
	}
	input.CommandID = uuid.New()
	input.Visibility = "owner"
	private := response[api.Version](t, author, "POST", articles, input, 201)
	own := response[api.Article](t, author, "GET", articleView(private), nil, 200)
	otherPath := attachment(private, own.Files[0].ID)
	reader.request(t, "GET", articleView(private), nil, 404)
	reader.request(t, "GET", otherPath, nil, 404)
	reader.request(t, "GET", attachment(v, own.Files[0].ID), nil, 404)
	if row := author.usage(t, 0, int64(len(data))).Items[0]; row.References != 2 {
		t.Fatal(row)
	}
	author.trash(t, file, true)
	reader.request(t, "GET", path, nil, 200)
	author.request(t, "GET", otherPath, nil, 200)

	report := s.report()
	report.ID = v.ID
	r := response[review.Version](t, another, "POST", "/api/reports", report, 201)
	userReview := "/api/review/cases/" + r.ID.String() + "/article"
	adminReview := "/api/admin/review/cases/" + r.ID.String() + "/article"
	url := func(base string, rev int) string {
		return fmt.Sprintf("%s/files/%s?revision=%d", base, view.Files[0].ID, rev)
	}
	reader.request(t, "GET", url(userReview, 1), nil, 403)
	grant := s.grant(identity.Moderator)
	owner.request(t, "PUT", "/api/admin/roles", grant, 200)
	reader.request(t, "GET", userReview+"?revision=1", nil, 200)
	reader.request(t, "GET", url(userReview, 1), nil, 200)
	owner.request(t, "GET", url(adminReview, 1), nil, 200)
	grant.Active = false
	grant.CommandID = uuid.New()
	grant.ExpectedRevision = 1
	owner.request(t, "PUT", "/api/admin/roles", grant, 200)
	reader.request(t, "GET", url(userReview, 1), nil, 403)
	edit := api.Revise{CommandID: uuid.New(), ExpectedRevision: 1, Manuscript: input.Manuscript}
	edit.Files = []api.Selection{}
	author.request(t, "PUT", articlePath(v.ID), edit, 409)
	decisions := "/api/admin/review/cases/" + r.ID.String() + "/decisions"
	withdrawn := response[review.Version](t, owner, "POST", decisions, decision(r, 1, "withdraw"), 200)
	for _, b := range []browser{reader, author} {
		b.request(t, "GET", articleView(v), nil, 404)
		b.request(t, "GET", path, nil, 404)
	}
	owner.request(t, "GET", url(adminReview, 1), nil, 404)
	author.request(t, "GET", otherPath, nil, 200)
	appeal := review.Appeal{CommandID: uuid.New(), ExpectedRevision: withdrawn.Revision, Reason: "请核对附件"}
	appealed := response[review.Version](t, author, "POST", "/api/my/cases/"+r.ID.String()+"/appeals", appeal, 200)
	owner.request(t, "GET", url(adminReview, 2), nil, 404)
	reviewer.request(t, "GET", url(adminReview, 1), nil, 404)
	reviewer.request(t, "GET", url(adminReview, 2), nil, 200)
	reviewer.request(t, "POST", decisions, decision(appealed, 2, "restore"), 200)
	reviewer.request(t, "GET", url(adminReview, 2), nil, 404)
	reader.request(t, "GET", path, nil, 404)
	v.Revision = 3
	reader.request(t, "GET", attachment(v, view.Files[0].ID), nil, 200)
}

func TestArticlesRevisionReferencesAndConcurrency(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	file := author.saveFile(t, "文件.txt", []byte("old"))
	input := s.article(file)
	v := response[api.Version](t, author, "POST", articles, input, 201)
	link := response[api.Article](t, author, "GET", articleView(v), nil, 200).Files[0].ID
	path := articlePath(v.ID)
	second := author.saveFile(t, "替换.txt", []byte("new"))
	edit := api.Revise{CommandID: uuid.New(), ExpectedRevision: 1, Manuscript: input.Manuscript}
	edit.Files = []api.Selection{{KeepID: link.String(), Caption: "保留"}}
	edit.Title = "新版"
	reader.request(t, "PUT", path, edit, 404)
	if got := simultaneous(t, author, "PUT", path, edit, edit); !slices.Equal(got, []int{200, 200}) {
		t.Fatal(got)
	}
	reader.request(t, "GET", articleView(v), nil, 404)
	reader.request(t, "GET", attachment(v, link), nil, 404)
	v.Revision = 2
	reader.request(t, "GET", attachment(v, link), nil, 200)
	bad := edit
	bad.CommandID = uuid.New()
	bad.ExpectedRevision = 2
	bad.Files = []api.Selection{{KeepID: uuid.NewString()}}
	author.request(t, "PUT", path, bad, 404)
	bad.Files = []api.Selection{{KeepID: link.String()}, {ObjectID: file.ID.String(), ObjectRevision: 2}}
	author.request(t, "PUT", path, bad, 400)
	edit.ExpectedRevision = 2
	edit.CommandID = uuid.New()
	edit.Files = []api.Selection{{ObjectID: second.ID.String(), ObjectRevision: 2}}
	other := edit
	other.CommandID = uuid.New()
	if got := simultaneous(t, author, "PUT", path, edit, other); !slices.Equal(got, []int{200, 409}) {
		t.Fatal(got)
	}
	v.Revision = 3
	current := response[api.Article](t, reader, "GET", articleView(v), nil, 200)
	if len(current.Files) != 1 || current.Files[0].ID == link {
		t.Fatal(current)
	}
	reader.request(t, "GET", attachment(v, link), nil, 404)
	if raw, _ := reader.request(t, "GET", attachment(v, current.Files[0].ID), nil, 200); string(raw) != "new" {
		t.Fatal("bad replacement")
	}
	for _, f := range author.usage(t, 0, 6).Items {
		if f.ID == file.ID && f.References != 0 || f.ID == second.ID && f.References != 1 {
			t.Fatal(f)
		}
	}
	var count int
	if err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM publishing.revisions WHERE thread_id=$1", v.ID).Scan(&count); err != nil || count != 3 {
		t.Fatal(count, err)
	}
}

func TestArticlesAtomicityAndInvalidInput(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	file := author.saveFile(t, "说明.txt", []byte("original"))
	in := s.article(file)
	reader.request(t, "POST", articles, in, 404)
	bad := in
	bad.Files = []api.Selection{{ObjectID: file.ID.String(), ObjectRevision: 1}}
	author.request(t, "POST", articles, bad, 409)
	bad.Files[0].ObjectRevision = 2
	bad.Files[0].Inline = true
	author.request(t, "POST", articles, bad, 400)
	bad.Files = []api.Selection{{KeepID: uuid.NewString()}}
	author.request(t, "POST", articles, bad, 400)
	bad.Blocks = []api.Block{{Kind: "heading", Spans: []api.Span{{Text: "链接", Link: "file:///tmp/private"}}}}
	author.request(t, "POST", articles, bad, 400)
	s.exec(t, "ALTER TABLE events.outbox ADD CONSTRAINT reject_articles CHECK (name<>'publishing.article.published')")
	author.request(t, "POST", articles, in, 503)
	for _, sql := range []string{"SELECT count(*) FROM community.threads WHERE kind='article'", "SELECT count(*) FROM publishing.revisions", "SELECT count(*) FROM publishing.articles", "SELECT count(*) FROM publishing.attachments", "SELECT count(*) FROM assets.bindings", "SELECT count(*) FROM audit.entries WHERE action='community.thread.published'", "SELECT count(*) FROM commands.receipts WHERE operation='publishing.publish'"} {
		var n int
		if err := s.pool.QueryRow(t.Context(), sql).Scan(&n); err != nil || n != 0 {
			t.Fatal(sql, n, err)
		}
	}
	s.exec(t, "ALTER TABLE events.outbox DROP CONSTRAINT reject_articles")
	if got := simultaneous(t, author, "POST", articles, in, in); !slices.Equal(got, []int{201, 201}) {
		t.Fatal(got)
	}
	if v := author.usage(t, 0, 8); len(v.Items) != 1 || v.Items[0].References != 1 {
		t.Fatal(v)
	}
}
