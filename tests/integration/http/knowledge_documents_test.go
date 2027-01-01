package http_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	docs "github.com/campusos/CampusOS/internal/domains/documents/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

const selections = libraryUser + "/documents"

func pick(doc, choice int64, mode string) api.ChooseDocument {
	return api.ChooseDocument{Change: libraryChange(choice), DocumentRevision: doc, Mode: mode}
}

func (b browser) addPrivate(t *testing.T, body string) docs.Reference {
	t.Helper()
	return response[docs.Reference](t, b, "POST", docsPath, newDoc(b.saveFile(t, "个人笔记.txt", []byte(body))), 201)
}

func (b browser) chosen(t *testing.T) []api.SelectedDocument {
	t.Helper()
	list := response[api.Choices](t, b, "GET", selections, nil, 200)
	if list.Items == nil {
		t.Fatal("missing array")
	}
	return list.Items
}

func TestKnowledgePrivateSearchScopesAndWithdrawal(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	guest := newBrowser(t, s.root)
	b := s.signedIn(t, s.data.Reader)
	other := s.signedIn(t, s.data.Author)
	const body = "记录明天的独立安排 αβ  和\nReview 笔记"
	doc := b.addPrivate(t, body)
	path := selections + "/" + doc.ID.String()
	for _, denied := range []browser{guest, s.owner(t)} {
		denied.request(t, "GET", selections, nil, 401)
		denied.request(t, "PUT", path, pick(1, 0, "text"), 401)
	}
	guest.request(t, "POST", libraryPublic+"/search", api.Search{Area: "document", Query: "复习"}, 400)
	other.request(t, "PUT", path, pick(1, 0, "text"), 404)
	b.request(t, "PUT", path, pick(2, 0, "text"), 404)
	b.request(t, "PUT", path, pick(1, 0, "all"), 400)
	b.request(t, "PUT", path, pick(1, 0, "off"), 409)
	if got := searchFor(t, b, "document", "复习"); len(got) > 0 || len(b.chosen(t)) != 0 {
		t.Fatal("automatic selection")
	}
	in := pick(1, 0, "title")
	if got := simultaneous(t, b, "PUT", path, in, in); !slices.Equal(got, []int{200, 200}) {
		t.Fatal(got)
	}
	in.Mode = "text"
	b.request(t, "PUT", path, in, 409)
	if v := response[api.DocumentChoice](t, other, "GET", path, nil, 200); v.Mode != "off" || v.Revision != 0 || v.DocumentRevision != 0 {
		t.Fatal(v)
	}
	if list := b.chosen(t); len(list) != 1 || list[0].Title != "复习材料" || !list[0].Current || list[0].Revision != 1 {
		t.Fatal(list)
	}
	if got := searchFor(t, b, "document", "独立"); len(got) > 0 {
		t.Fatal("title disclosed body")
	}
	titles := searchFor(t, b, "document", "复习")
	if len(titles) != 1 || titles[0].Summary != "" || titles[0].Source.Kind != "document" {
		t.Fatal(titles)
	}
	title := titles[0].Source
	if got := response[api.Reading](t, b, "POST", openCitation, title, 200); got.Body != "" || got.Title != "复习材料" {
		t.Fatal(got)
	}
	b.request(t, "PUT", path, pick(1, 1, "text"), 200)
	b.request(t, "POST", openCitation, title, 404)
	if len(searchFor(t, b, "all", "独立")) != 0 || len(searchFor(t, b, "document", "我的文档")) != 0 {
		t.Fatal("private text crossed areas or matched metadata")
	}
	for range 2 {
		got := searchFor(t, b, "document", "αβ 和  REview")
		if len(got) != 1 || !strings.Contains(got[0].Summary, "独立安排") || got[0].Source.ScopeRevision != 2 {
			t.Fatal(got)
		}
	}
	src := searchFor(t, b, "document", "复习")[0].Source
	if got := response[api.Reading](t, b, "POST", openCitation, src, 200); got.Body != body {
		t.Fatal(got)
	}
	guest.request(t, "POST", libraryPublic+"/resolve", src, 404)
	other.request(t, "POST", openCitation, src, 404)
	if len(other.chosen(t)) != 0 || len(searchFor(t, other, "document", "复习")) != 0 {
		t.Fatal("cross-account results")
	}
	s.indexed(t, "document", 0)
	// No bodies in durable selections, receipts, outbox, or audit rows.
	for _, table := range []string{"knowledge.document_grants", "commands.receipts", "events.outbox", "audit.entries"} {
		var found bool
		if err := s.pool.QueryRow(t.Context(), "SELECT EXISTS (SELECT FROM "+table+" t WHERE row_to_json(t)::text LIKE '%独立安排%' OR row_to_json(t)::text LIKE '%复习材料%')").Scan(&found); err != nil || found {
			t.Fatal(table, found, err)
		}
	}
	b.request(t, "PUT", path, pick(1, 1, "off"), 409)
	a, z := s.orderedOnRow(t, "SELECT id FROM knowledge.document_grants WHERE document_id=$1 FOR UPDATE", doc.ID,
		func() <-chan int { return sendCommand(t, b, "PUT", path, pick(1, 2, "off"), nil) },
		func() <-chan int { return sendCommand(t, b, "POST", openCitation, src, nil) })
	if a != 200 || z != 404 {
		t.Fatal(a, z)
	}
	b.request(t, "POST", openCitation, src, 404)
	if len(searchFor(t, b, "document", "复习")) != 0 || len(b.chosen(t)) != 0 {
		t.Fatal("withdrawal not immediate")
	}
	b.request(t, "PUT", path, pick(1, 3, "text"), 200)
	b.request(t, "POST", openCitation, src, 404)
}

func TestKnowledgePrivateSelectionDoesNotFollowVersions(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	b := s.signedIn(t, s.data.Reader)
	doc := b.addPrivate(t, "初稿文字")
	path := docsPath + "/" + doc.ID.String()
	choice := selections + "/" + doc.ID.String()
	b.request(t, "PUT", choice, pick(1, 0, "text"), 200)
	ref := searchFor(t, b, "document", "初稿")[0].Source
	b.request(t, "POST", path+"/versions", docs.Replace{Change: changeDoc(1), File: b.saveFile(t, "替换.txt", []byte("下版文字"))}, 200)
	b.request(t, "POST", openCitation, ref, 404)
	if len(searchFor(t, b, "document", "文字")) != 0 {
		t.Fatal("version change inherited consent")
	}
	if list := b.chosen(t); len(list) != 1 || list[0].Current || list[0].Title != "" {
		t.Fatal(list)
	}
	// Allow explicit new consent before the old version's event arrives.
	b.request(t, "PUT", choice, pick(2, 1, "text"), 200)
	s.drainIndex(t)
	if len(searchFor(t, b, "document", "下版")) != 1 {
		t.Fatal("late event cancelled new grant")
	}
	b.request(t, "PUT", path+"/current", docs.Select{Change: changeDoc(2), Version: 1}, 200)
	if len(searchFor(t, b, "document", "文字")) != 0 {
		t.Fatal("restoring a file renewed consent")
	}
	b.request(t, "POST", openCitation, ref, 404)
	s.drainIndex(t)
	if len(b.chosen(t)) != 0 {
		t.Fatal("worker did not invalidate")
	}
	b.request(t, "PUT", choice, pick(3, 3, "text"), 200)
	b.request(t, "PUT", path+"/title", docs.Rename{Change: changeDoc(3), Title: "最新复习"}, 200)
	if len(searchFor(t, b, "document", "复习")) != 0 {
		t.Fatal("rename did not invalidate")
	}
	b.request(t, "PUT", choice, pick(3, 4, "off"), 200)
	b.request(t, "PUT", choice, pick(4, 5, "text"), 200)
	b.request(t, "PUT", path+"/trash", docs.Trash{Change: changeDoc(4), Trashed: true}, 200)
	if len(searchFor(t, b, "document", "文字")) != 0 {
		t.Fatal("trash did not invalidate")
	}
	b.request(t, "PUT", path+"/trash", docs.Trash{Change: changeDoc(5), Trashed: false}, 200)
	if len(searchFor(t, b, "document", "文字")) != 0 {
		t.Fatal("restoring renewed consent")
	}
	b.request(t, "PUT", choice, pick(6, 6, "title"), 200)
	b.request(t, "PUT", path+"/trash", docs.Trash{Change: changeDoc(6), Trashed: true}, 200)
	b.request(t, "POST", path+"/purge", changeDoc(7), 200)
	if len(searchFor(t, b, "document", "复习")) != 0 {
		t.Fatal("purge did not invalidate")
	}
	s.drainIndex(t)
	if len(b.chosen(t)) != 0 {
		t.Fatal("stale selection")
	}
}

func TestKnowledgePrivateTextEligibility(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	b := s.signedIn(t, s.data.Reader)
	for name, data := range map[string][]byte{"课外读物.pdf": []byte("%PDF-1.7\n% test\n%%EOF\n"), "长文本.txt": bytes.Repeat([]byte("t"), docs.TextLimit+1)} {
		doc := response[docs.Reference](t, b, "POST", docsPath, newDoc(b.saveFile(t, name, data)), 201)
		path := selections + "/" + doc.ID.String()
		if raw, _ := b.request(t, "PUT", path, pick(1, 0, "text"), 409); !bytes.Contains(raw, []byte("text_index_unavailable")) {
			t.Fatal(string(raw))
		}
		b.request(t, "PUT", path, pick(1, 0, "title"), 200)
	}
	if got := searchFor(t, b, "document", "复习"); len(got) != 2 {
		t.Fatal(got)
	}
	doc := b.addPrivate(t, strings.Repeat("a", docs.TextLimit-6)+"末尾")
	b.request(t, "PUT", selections+"/"+doc.ID.String(), pick(1, 0, "text"), 200)
	if hits := searchFor(t, b, "document", "末尾"); len(hits) != 1 || !strings.HasSuffix(hits[0].Summary, "末尾") {
		t.Fatal(hits)
	}
}

func TestKnowledgePrivatePagingAndConcurrentLimit(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	b := s.signedIn(t, s.data.Reader)
	f := b.saveFile(t, "共享原件.txt", []byte("共同练习"))
	var paths []string
	for i := range 33 {
		d := response[docs.Reference](t, b, "POST", docsPath, newDoc(f), 201)
		path := selections + "/" + d.ID.String()
		paths = append(paths, path)
		if i < 31 {
			b.request(t, "PUT", path, pick(1, 0, "title"), 200)
		}
	}
	start := make(chan struct{})
	x := sendCommand(t, b, "PUT", paths[31], pick(1, 0, "title"), start)
	y := sendCommand(t, b, "PUT", paths[32], pick(1, 0, "title"), start)
	close(start)
	a, z := <-x, <-y
	if (a != 200 || z != 409) && (a != 409 || z != 200) {
		t.Fatal(a, z)
	}
	if got := b.chosen(t); len(got) != 32 {
		t.Fatal(len(got))
	}
	query := api.Search{Area: "document", Query: "复习"}
	page := response[api.Results](t, b, "POST", memberSearch, query, 200)
	if len(page.Items) != 20 || page.NextCursor == "" {
		t.Fatal(page)
	}
	query.Cursor = page.NextCursor
	second := response[api.Results](t, b, "POST", memberSearch, query, 200)
	if len(second.Items) != 12 || second.NextCursor != "" {
		t.Fatal(second)
	}
	seen := map[uuid.UUID]bool{}
	for _, hit := range append(page.Items, second.Items...) {
		if seen[hit.Source.ID] {
			t.Fatal("duplicate result")
		}
		seen[hit.Source.ID] = true
	}
	s.signedIn(t, s.data.Author).request(t, "POST", memberSearch, query, 400)
	query.Area = "all"
	b.request(t, "POST", memberSearch, query, 400)
	b.request(t, "PUT", paths[0], pick(1, 1, "text"), 200)
	b.request(t, "PUT", paths[0], pick(1, 2, "off"), 200)
	free := paths[32]
	if a == 409 {
		free = paths[31]
	}
	b.request(t, "PUT", free, pick(1, 0, "title"), 200)
}
