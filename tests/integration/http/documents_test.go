package http_test

import (
	"bytes"
	"fmt"
	"net/url"
	"slices"
	"testing"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/documents/api"
	article "github.com/campusos/CampusOS/internal/domains/publishing/api"
)

const docsPath = "/api/documents"

func changeDoc(n int64) api.Change { return api.Change{CommandID: uuid.New(), ExpectedRevision: n} }
func newDoc(f assets.Version) api.Create {
	return api.Create{CommandID: uuid.New(), Title: "  复习材料  ", File: f}
}
func (b browser) documents(t *testing.T, query string) api.Page {
	t.Helper()
	p := response[api.Page](t, b, "GET", docsPath+query, nil, 200)
	if p.Items == nil {
		t.Fatal("missing document array")
	}
	return p
}

func TestDocumentsLifecycleAndSharedOriginal(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	owner := s.owner(t)
	owner.request(t, "GET", docsPath, nil, 401)
	one := author.saveFile(t, "第一版.txt", []byte("original"))
	two := author.saveFile(t, "第二版.txt", []byte("second"))
	third := author.saveFile(t, "第三版.txt", []byte("third"))
	input := newDoc(one)
	reader.request(t, "POST", docsPath, input, 404)
	if got := simultaneous(t, author, "POST", docsPath, input, input); !slices.Equal(got, []int{201, 201}) {
		t.Fatal(got)
	}
	v := response[api.Reference](t, author, "POST", docsPath, input, 201)
	if v.ID == uuid.Nil || v.Revision != 1 {
		t.Fatal(v)
	}
	input.Title = "不同标题"
	author.request(t, "POST", docsPath, input, 409)
	input.CommandID = uuid.New()
	input.Title = " \n "
	author.request(t, "POST", docsPath, input, 400)
	path := docsPath + "/" + v.ID.String()
	first := path + "/original?revision=1"
	if page := author.documents(t, ""); len(page.Items) != 1 || page.Items[0].Title != "复习材料" || page.Items[0].Current.Name != "第一版.txt" || page.Items[0].Reference != v {
		t.Fatal(page)
	}
	if len(reader.documents(t, "").Items) != 0 {
		t.Fatal("private documents visible to reader")
	}
	for _, p := range []string{first, first + "&version=1", path + "/versions?revision=1"} {
		reader.request(t, "GET", p, nil, 404)
	}
	author.request(t, "GET", first+"&version=01", nil, 400)
	author.request(t, "GET", path+"/versions?revision=1&before=-1", nil, 400)
	reader.request(t, "PUT", path+"/title", api.Rename{Change: changeDoc(1), Title: "篡改"}, 404)
	author.request(t, "POST", path+"/purge", changeDoc(1), 409)
	author.request(t, "POST", path+"/versions", api.Replace{Change: changeDoc(1), File: one}, 409)
	wrong := two
	wrong.Revision++
	author.request(t, "POST", path+"/versions", api.Replace{Change: changeDoc(1), File: wrong}, 409)
	if row := author.usage(t, 0, 19).Items[2]; row.References != 1 {
		t.Fatal("duplicate hold", row)
	}
	av := response[article.Version](t, author, "POST", articles, s.article(one), 201)
	articleView := response[article.Article](t, reader, "GET", articleView(av), nil, 200)
	shared := attachment(av, articleView.Files[0].ID)
	author.trash(t, one, true)
	if raw, _ := author.request(t, "GET", first, nil, 200); string(raw) != "original" {
		t.Fatal("hold did not retain file")
	}
	second := api.Replace{Change: changeDoc(1), File: two}
	author.request(t, "POST", path+"/versions", second, 200)
	author.request(t, "GET", first, nil, 404)
	author.request(t, "GET", first+"&version=1", nil, 404)
	raw, _ := author.request(t, "GET", path+"/versions?revision=2", nil, 200)
	if bytes.Contains(raw, []byte(one.ID.String())) || bytes.Contains(raw, []byte(two.ID.String())) {
		t.Fatal("storage identifiers escaped")
	}
	if raw, _ = author.request(t, "GET", path+"/original?revision=2&version=1", nil, 200); string(raw) != "original" {
		t.Fatal("wrong history file")
	}
	author.request(t, "POST", path+"/versions/remove", api.Select{Change: changeDoc(2), Version: 2}, 409)
	author.request(t, "PUT", path+"/current", api.Select{Change: changeDoc(2), Version: 1}, 200)
	author.request(t, "GET", first, nil, 404)
	author.request(t, "POST", path+"/versions/remove", api.Select{Change: changeDoc(3), Version: 2}, 200)
	author.request(t, "GET", path+"/original?revision=4&version=2", nil, 404)
	author.request(t, "POST", path+"/versions", api.Replace{Change: changeDoc(4), File: third}, 200)
	author.request(t, "PUT", path+"/title", api.Rename{Change: changeDoc(5), Title: "新讲义"}, 200)
	if page := author.documents(t, ""); page.Items[0].Title != "新讲义" || page.Items[0].Current.Number != 3 || page.Items[0].Revision != 6 {
		t.Fatal(page)
	}
	author.request(t, "PUT", path+"/trash", api.Trash{Change: changeDoc(6), Trashed: true}, 200)
	if len(author.documents(t, "").Items) != 0 || len(author.documents(t, "?view=trash").Items) != 1 || len(reader.documents(t, "?view=trash").Items) != 0 {
		t.Fatal("incorrect trash scope")
	}
	author.request(t, "GET", path+"/original?revision=7", nil, 404)
	author.request(t, "GET", path+"/versions?revision=7", nil, 404)
	author.request(t, "PUT", path+"/title", api.Rename{Change: changeDoc(7), Title: "不应保存"}, 409)
	author.request(t, "PUT", path+"/trash", api.Trash{Change: changeDoc(7)}, 200)
	author.request(t, "GET", path+"/original?revision=6", nil, 404)
	if raw, _ = author.request(t, "GET", path+"/original?revision=8", nil, 200); string(raw) != "third" {
		t.Fatal("wrong restored file")
	}
	author.request(t, "PUT", path+"/trash", api.Trash{Change: changeDoc(8), Trashed: true}, 200)
	del := changeDoc(9)
	reader.request(t, "POST", path+"/purge", del, 404)
	for range 2 {
		author.request(t, "POST", path+"/purge", del, 200)
	}
	author.request(t, "POST", path+"/purge", changeDoc(9), 404)
	author.request(t, "GET", path+"/original?revision=8", nil, 404)
	if raw, _ = reader.request(t, "GET", shared, nil, 200); string(raw) != "original" {
		t.Fatal("another source lost original")
	}
	var versions, holds, sharedHolds int
	err := s.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM documents.versions),
 (SELECT count(*) FROM assets.bindings WHERE source='documents'),
 (SELECT count(*) FROM assets.bindings WHERE source='publishing')`).Scan(&versions, &holds, &sharedHolds)
	if err != nil || versions != 0 || holds != 0 || sharedHolds != 1 {
		t.Fatal(versions, holds, sharedHolds, err)
	}
}

func TestDocumentsPagingAndHistory(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	b := s.signedIn(t, s.data.Author)
	other := s.signedIn(t, s.data.Reader)
	one := b.saveFile(t, "初版.txt", []byte("origin"))
	for range 21 {
		b.request(t, "POST", docsPath, newDoc(one), 201)
	}
	s.exec(t, "UPDATE documents.items SET created_at='2026-01-01'")
	p := b.documents(t, "")
	if len(p.Items) != 20 || p.NextCursor == "" {
		t.Fatal(p)
	}
	suffix := "?cursor=" + url.QueryEscape(p.NextCursor)
	more := b.documents(t, suffix)
	if len(more.Items) != 1 || more.NextCursor != "" {
		t.Fatal(more)
	}
	for _, item := range p.Items {
		if item.ID == more.Items[0].ID {
			t.Fatal("duplicate page item")
		}
	}
	b.request(t, "GET", docsPath+suffix+"&view=trash", nil, 400)
	other.request(t, "GET", docsPath+suffix, nil, 400)
	b.request(t, "GET", docsPath+"?view=all", nil, 400)
	path := docsPath + "/" + p.Items[0].ID.String()
	for n := range 21 {
		f := b.saveFile(t, fmt.Sprintf("讲义%d.txt", n), []byte(fmt.Sprint("revision ", n)))
		b.request(t, "POST", path+"/versions", api.Replace{Change: changeDoc(int64(n + 1)), File: f}, 200)
	}
	q := path + "/versions?revision=22"
	versions := response[api.History](t, b, "GET", q, nil, 200)
	if len(versions.Items) != 20 || versions.NextBefore != "3" || versions.Items[0].Number != 22 {
		t.Fatal(versions)
	}
	tail := response[api.History](t, b, "GET", q+"&before="+versions.NextBefore, nil, 200)
	if len(tail.Items) != 2 || tail.Items[0].Number != 2 || tail.Items[1].Number != 1 || tail.NextBefore != "" {
		t.Fatal(tail)
	}
	b.request(t, "PUT", path+"/trash", api.Trash{Change: changeDoc(22), Trashed: true}, 200)
	b.request(t, "POST", path+"/purge", changeDoc(23), 200)
	var count int
	if err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM assets.bindings WHERE source='documents'").Scan(&count); err != nil || count != 20 {
		t.Fatal(err, count)
	}
}
func TestDocumentsAtomicChanges(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	b := s.signedIn(t, s.data.Author)
	first := b.saveFile(t, "记录.txt", []byte("1"))
	next := b.saveFile(t, "补充.txt", []byte("2"))
	after := b.saveFile(t, "另一个.txt", []byte("3"))
	v := response[api.Reference](t, b, "POST", docsPath, newDoc(first), 201)
	path := docsPath + "/" + v.ID.String()
	replacement := api.Replace{Change: changeDoc(1), File: next}
	check := func(holds, revision int) {
		t.Helper()
		var a, c, d int
		err := s.pool.QueryRow(t.Context(), `SELECT revision,(SELECT count(*) FROM documents.versions),
  (SELECT count(*) FROM assets.bindings WHERE source='documents') FROM documents.items WHERE id=$1`, v.ID).Scan(&a, &c, &d)
		if err != nil || a != revision || c != holds || d != holds {
			t.Fatal(a, c, d, err)
		}
	}
	for _, failure := range []struct{ table, check string }{
		{"documents.versions", "number<>2"}, {"audit.entries", "action<>'documents.replace'"},
		{"events.outbox", "name<>'documents.version.added'"}, {"commands.receipts", "operation<>'documents.replace'"},
	} {
		s.exec(t, "ALTER TABLE "+failure.table+" ADD CONSTRAINT reject_replace CHECK ("+failure.check+")")
		b.request(t, "POST", path+"/versions", replacement, 503)
		s.exec(t, "ALTER TABLE "+failure.table+" DROP CONSTRAINT reject_replace")
		check(1, 1)
	}
	if got := simultaneous(t, b, "POST", path+"/versions", replacement, api.Replace{Change: changeDoc(1), File: after}); !slices.Equal(got, []int{200, 409}) {
		t.Fatal(got)
	}
	check(2, 2)
	b.request(t, "PUT", path+"/trash", api.Trash{Change: changeDoc(2), Trashed: true}, 200)
	del := changeDoc(3)
	s.exec(t, "ALTER TABLE events.outbox ADD CONSTRAINT reject_purge CHECK (name<>'documents.item.purged')")
	b.request(t, "POST", path+"/purge", del, 503)
	s.exec(t, "ALTER TABLE events.outbox DROP CONSTRAINT reject_purge")
	check(2, 3)
	b.request(t, "POST", path+"/purge", del, 200)
}

func TestDocumentsWithdrawalOrder(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	b := s.signedIn(t, s.data.Author)
	file := b.saveFile(t, "原件.txt", []byte("retained"))
	for _, trashFirst := range []bool{false, true} {
		v := response[api.Reference](t, b, "POST", docsPath, newDoc(file), 201)
		path := docsPath + "/" + v.ID.String()
		read := func() <-chan int { return sendGet(t, b, path+"/original?revision=1") }
		trash := func() <-chan int {
			return sendCommand(t, b, "PUT", path+"/trash", api.Trash{Change: changeDoc(1), Trashed: true}, nil)
		}
		first, second, want := read, trash, 200
		if trashFirst {
			first, second, want = trash, read, 404
		}
		if x, y := s.orderedOnRow(t, "SELECT id FROM documents.items WHERE id=$1 FOR UPDATE", v.ID, first, second); x != 200 || y != want {
			t.Fatal(trashFirst, x, y)
		}
		b.request(t, "GET", path+"/original?revision=1", nil, 404)
	}
}
