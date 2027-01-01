package http_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

const libraryAdmin = "/api/admin/knowledge"
const libraryUser = "/api/knowledge"
const libraryPublic = "/api/public/knowledge"
const collections = libraryAdmin + "/collections"
const materials = libraryAdmin + "/materials"

func libraryChange(n int64) api.Change { return api.Change{CommandID: uuid.New(), ExpectedRevision: n} }
func grouping(audience string, ids ...uuid.UUID) api.SetCollection {
	return api.SetCollection{Change: libraryChange(0), CollectionInfo: api.CollectionInfo{Name: " 学习服务 ", Audience: audience, Enabled: true}, Members: append([]uuid.UUID{}, ids...)}
}

func release(c api.Reference) api.Write {
	return api.Write{Change: libraryChange(0), Collection: c, Action: "publish", Content: api.Content{
		Title: "  图书馆开放时间  ", Origin: "图书馆办公室", Body: "自习室周一至周五开放。\r\n闭馆前请带好随身物品。"}}
}

func edition(prefix string, m api.Reference) string {
	return fmt.Sprintf("%s/materials/%s?revision=%d", prefix, m.ID, m.Revision)
}

func item(prefix string, c api.Reference) string {
	return prefix + "/collections/" + c.ID.String() + "/materials"
}

func TestKnowledgeOfficialRevisions(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	guest := newBrowser(t, s.root)
	owner := s.owner(t)
	reviewer := s.withReviewer(t, owner)
	reader := s.signedIn(t, s.data.Reader)
	group := grouping("public")
	guest.request(t, "GET", collections, nil, 401)
	reviewer.request(t, "POST", collections, group, 403)
	reader.request(t, "GET", collections, nil, 401)
	guest.request(t, "GET", libraryUser+"/collections", nil, 401)
	if statuses := simultaneous(t, owner, "POST", collections, group, group); !slices.Equal(statuses, []int{201, 201}) {
		t.Fatal(statuses)
	}
	c := response[api.Reference](t, owner, "POST", collections, group, 201)
	owner.request(t, "POST", collections, grouping("public"), 409)
	directory := response[api.Directory](t, guest, "GET", libraryPublic+"/collections", nil, 200)
	if len(directory.Collections) != 1 || directory.Collections[0].Name != "学习服务" {
		t.Fatal(directory)
	}
	in := release(c)
	in.Action = "draft"
	draft := response[api.Reference](t, owner, "POST", materials, in, 201)
	path := materials + "/" + draft.ID.String()
	hidden := func(m api.Reference) {
		t.Helper()
		guest.request(t, "GET", edition(libraryPublic, m), nil, 404)
		reader.request(t, "GET", edition(libraryUser, m), nil, 404)
	}
	hidden(draft)
	empty := response[api.Page](t, guest, "GET", item(libraryPublic, c), nil, 200)
	if empty.Items == nil || len(empty.Items) != 0 {
		t.Fatal(empty)
	}
	owner.request(t, "POST", path+"/withdraw", api.Withdraw{Change: libraryChange(1), Collection: c}, 409)
	in = release(c)
	in.Change = libraryChange(draft.Revision)
	v := response[api.Reference](t, owner, "PUT", path, in, 200)
	hidden(draft)
	in.CommandID = uuid.New()
	owner.request(t, "PUT", path, in, 409)
	in.Action = "draft"
	in.Change = libraryChange(v.Revision)
	in.Title = "尚未核准"
	in.Body = "草拟中的新安排"
	next := response[api.Reference](t, owner, "PUT", path, in, 200)
	hidden(next)
	current := response[api.Edition](t, guest, "GET", edition(libraryPublic, v), nil, 200)
	if current.Reference != v || current.Body != "自习室周一至周五开放。\n闭馆前请带好随身物品。" || current.Collection.Reference != c {
		t.Fatal(current)
	}
	reader.request(t, "GET", edition(libraryUser, v), nil, 200)
	data, _ := guest.request(t, "GET", item(libraryPublic, c), nil, 200)
	for _, secret := range []string{"尚未核准", "action", "publishedRevision", "members", "editorId"} {
		if bytes.Contains(data, []byte(secret)) {
			t.Fatalf("unexpected %q in %s", secret, data)
		}
	}
	reviewer.request(t, "GET", edition(libraryAdmin, next), nil, 403)
	owner.request(t, "GET", edition(libraryAdmin, next), nil, 200)
	staging := response[api.Records](t, owner, "GET", item(libraryAdmin, c), nil, 200)
	if len(staging.Items) != 1 || staging.Items[0].PublishedRevision != v.Revision || staging.Items[0].Title != in.Title {
		t.Fatal(staging)
	}
	out := response[api.Reference](t, owner, "POST", path+"/withdraw", api.Withdraw{Change: libraryChange(next.Revision), Collection: c}, 200)
	hidden(v)
	hidden(out)
	history := response[api.History](t, owner, "GET", path+"/history", nil, 200)
	if len(history.Items) != 4 || history.Items[0].Action != "withdraw" || history.Items[0].PublishedRevision != 0 {
		t.Fatal(history)
	}
	// Restore from the original approved copy, issuing a new public version.
	old := response[api.Revision](t, owner, "GET", edition(libraryAdmin, v), nil, 200)
	in = release(c)
	in.Body = old.Body
	in.Change = libraryChange(out.Revision)
	restored := response[api.Reference](t, owner, "PUT", path, in, 200)
	hidden(v)
	guest.request(t, "GET", edition(libraryPublic, restored), nil, 200)
}

func TestKnowledgeCollectionAccessAndRemoval(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	guest := newBrowser(t, s.root)
	owner := s.owner(t)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	id := s.data.Reader.Account.ID
	owner.request(t, "POST", collections, grouping("campus", id), 400)
	owner.request(t, "POST", collections, grouping("selected", id, id), 400)
	owner.request(t, "POST", collections, grouping("selected", uuid.New()), 409)
	group := grouping("selected", id)
	c := response[api.Reference](t, owner, "POST", collections, group, 201)
	m := response[api.Reference](t, owner, "POST", materials, release(c), 201)
	listing := item(libraryUser, c)
	path := edition(libraryUser, m)
	guest.request(t, "GET", edition(libraryPublic, m), nil, 404)
	reader.request(t, "GET", edition(libraryPublic, m), nil, 404)
	author.request(t, "GET", path, nil, 404)
	author.request(t, "GET", listing, nil, 404)
	reader.request(t, "GET", listing, nil, 200)
	reader.request(t, "GET", path, nil, 200)
	data, _ := reader.request(t, "GET", libraryUser+"/collections", nil, 200)
	if bytes.Contains(data, []byte(id.String())) {
		t.Fatal("member list exposed")
	}
	manage := response[api.Management](t, owner, "GET", collections, nil, 200)
	if len(manage.Collections) != 1 || len(manage.Collections[0].Members) != 1 || manage.Collections[0].Members[0].ID != id {
		t.Fatal(manage)
	}
	change := collections + "/" + c.ID.String()
	group.Change = libraryChange(c.Revision)
	group.Members = []uuid.UUID{s.data.Author.Account.ID}
	a, b := s.orderedOnRow(t, "SELECT id FROM knowledge.collections WHERE id=$1 FOR UPDATE", c.ID, func() <-chan int {
		return sendCommand(t, owner, "PUT", change, group, nil)
	}, func() <-chan int { return sendGet(t, reader, path) })
	if a != 200 || b != 404 {
		t.Fatal(a, b)
	}
	author.request(t, "GET", path, nil, 200)
	reader.request(t, "GET", listing, nil, 404)
	stale := release(c)
	stale.Change = libraryChange(m.Revision)
	owner.request(t, "PUT", materials+"/"+m.ID.String(), stale, 409)
	group = grouping("campus")
	group.Change = libraryChange(2)
	group.Enabled = false
	inactive := response[api.Reference](t, owner, "PUT", change, group, 200)
	author.request(t, "GET", path, nil, 404)
	owner.request(t, "POST", materials, release(inactive), 409)
	group.Enabled = true
	group.Change = libraryChange(inactive.Revision)
	owner.request(t, "PUT", change, group, 200)
	guest.request(t, "GET", edition(libraryPublic, m), nil, 404)
	reader.request(t, "GET", path, nil, 200)
	author.request(t, "GET", path, nil, 200)
}

func TestKnowledgeCatalogPaginationAndRollback(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	owner := s.owner(t)
	guest := newBrowser(t, s.root)
	c := response[api.Reference](t, owner, "POST", collections, grouping("public"), 201)
	const block = "ALTER TABLE events.outbox ADD CONSTRAINT hold_knowledge CHECK (name<>'knowledge.material.changed') NOT VALID"
	s.exec(t, block)
	input := release(c)
	owner.request(t, "POST", materials, input, 503)
	empty := response[api.Records](t, owner, "GET", item(libraryAdmin, c), nil, 200)
	if len(empty.Items) != 0 {
		t.Fatal(empty)
	}
	s.exec(t, "ALTER TABLE events.outbox DROP CONSTRAINT hold_knowledge")
	first := response[api.Reference](t, owner, "POST", materials, input, 201)
	path := materials + "/" + first.ID.String()
	var last api.Reference
	for i := 1; i <= 20; i++ {
		in := release(c)
		in.Title = fmt.Sprintf("学习资料 %d", i)
		last = response[api.Reference](t, owner, "POST", materials, in, 201)
		in.Change = libraryChange(int64(i))
		owner.request(t, "PUT", path, in, 200)
	}
	url := item(libraryPublic, c)
	page := response[api.Page](t, guest, "GET", url, nil, 200)
	if len(page.Items) != 20 || page.NextCursor == "" {
		t.Fatal(page)
	}
	after := response[api.Page](t, guest, "GET", url+"?cursor="+page.NextCursor, nil, 200)
	if len(after.Items) != 1 || after.NextCursor != "" || after.Items[0].ID == last.ID {
		t.Fatal(after)
	}
	owner.request(t, "GET", item(libraryAdmin, c)+"?cursor="+page.NextCursor, nil, 400)
	record := response[api.History](t, owner, "GET", path+"/history", nil, 200)
	if len(record.Items) != 20 || record.NextBefore != "2" {
		t.Fatal(record)
	}
	earlier := response[api.History](t, owner, "GET", path+"/history?before=2", nil, 200)
	if len(earlier.Items) != 1 || earlier.Items[0].Reference != first {
		t.Fatal(earlier)
	}
	guest.request(t, "GET", edition(libraryPublic, first), nil, 404)
}
