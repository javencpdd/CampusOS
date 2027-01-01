package http_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

// Count all publishing rows (excluding installer actions) so a
// rolled-back business write with an orphan event cannot pass the test.
func (s instance) assertPublished(t *testing.T, want int) {
	t.Helper()
	for _, table := range []string{"community.threads", "audit.entries WHERE action='community.publishThread'", "events.outbox WHERE name='community.thread.published'", "commands.receipts WHERE operation='community.publishThread'"} {
		var count int
		if err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != want {
			t.Fatalf("%s=%d want %d: %v", table, count, want, err)
		}
	}
}

func (s instance) thread() api.NewThread {
	return api.NewThread{BoardID: s.data.Board.ID, CommandID: uuid.New(), Title: "图书馆自习", Body: "明天下午三点。", Visibility: api.Members}
}

type submitted struct {
	result  api.Reference
	request string
	err     error
}

func (b browser) submit(data []byte) submitted {
	res, err := b.client.Post(b.root+"/api/threads", "application/json", bytes.NewReader(data))
	if err != nil {
		return submitted{err: err}
	}
	defer res.Body.Close()
	if res.StatusCode != 201 {
		return submitted{err: fmt.Errorf("status %d", res.StatusCode)}
	}
	var ref api.Reference
	err = json.NewDecoder(res.Body).Decode(&ref)
	return submitted{ref, res.Header.Get("X-Request-ID"), err}
}

func TestPublishConcurrentReceiptAndAuthority(t *testing.T) {
	t.Parallel()
	s := start(t)
	b := s.signedIn(t, s.data.Author)
	input := s.thread()
	s.assertPublished(t, 2)
	data, _ := json.Marshal(input)
	var workers sync.WaitGroup
	ready := make(chan struct{})
	results := make(chan submitted, 10)
	for range cap(results) {
		workers.Go(func() { <-ready; results <- b.submit(data) })
	}
	close(ready)
	workers.Wait()
	close(results)
	var first api.Reference
	requests := map[string]bool{}
	for r := range results {
		if r.err != nil || r.result.ID == uuid.Nil || r.result.Revision != 1 || requests[r.request] || r.request == "" {
			t.Fatalf("unexpected POST result: %+v", r)
		}
		if first.ID == uuid.Nil {
			first = r.result
		}
		if r.result != first {
			t.Fatal("duplicate thread")
		}
		requests[r.request] = true
	}
	s.assertPublished(t, 3)
	var origin string
	err := s.pool.QueryRow(t.Context(), `SELECT e.correlation_id::text FROM events.outbox e
 JOIN commands.receipts c USING(resource_id,correlation_id)
 JOIN audit.entries a ON e.resource_id=a.resource_id
 WHERE c.actor_id=$1 AND c.command_id=$2 AND a.actor_id=$1 AND c.operation=a.action
 AND e.resource_id=$3 AND c.revision=a.revision AND c.revision=e.resource_version
 AND e.name='community.thread.published' AND e.schema_version=1`, s.data.Author.Account.ID, input.CommandID, first.ID).Scan(&origin)
	if err != nil || !requests[origin] {
		t.Fatalf("uncorrelated event: %v", err)
	}
	reader := s.signedIn(t, s.data.Reader)
	raw, _ := reader.request(t, "GET", "/api/threads/"+first.ID.String(), nil, 200)
	var view api.Thread
	if json.Unmarshal(raw, &view) != nil || view.Body != input.Body || view.Mine || view.Revision != 1 {
		t.Fatal("reader cannot see published content")
	}
	changed := input
	changed.Body += "不同参数"
	b.request(t, "POST", "/api/threads", changed, 409)
	s.assertPublished(t, 3)
	// A different principal may independently choose the same UUID.
	reader.request(t, "POST", "/api/threads", input, 201)
	s.assertPublished(t, 4)
	s.exec(t, "UPDATE community.boards SET enabled=false WHERE id=$1", input.BoardID)
	b.request(t, "POST", "/api/threads", input, 404)
	b.request(t, "POST", "/api/threads", s.thread(), 404)
	s.exec(t, "UPDATE community.boards SET enabled=true WHERE id=$1", input.BoardID)
	s.exec(t, "UPDATE identity.accounts SET enabled=false WHERE id=$1", s.data.Author.Account.ID)
	b.request(t, "POST", "/api/threads", input, 401)
	b.request(t, "POST", "/api/threads", s.thread(), 401)
	s.assertPublished(t, 4)
}

func TestPublishRollsBackEveryTable(t *testing.T) {
	t.Parallel()
	s := start(t)
	b := s.signedIn(t, s.data.Author)
	n := 2
	for _, table := range []string{"audit.entries", "events.outbox", "commands.receipts"} {
		t.Run(table, func(t *testing.T) {
			input := s.thread()
			s.exec(t, "ALTER TABLE "+table+" ADD CONSTRAINT reject_test CHECK(false) NOT VALID")
			b.request(t, "POST", "/api/threads", input, 503)
			s.assertPublished(t, n)
			s.exec(t, "ALTER TABLE "+table+" DROP CONSTRAINT reject_test")
			b.request(t, "POST", "/api/threads", input, 201)
			n++
			s.assertPublished(t, n)
		})
	}
}

func TestPublishRejectsInvalidInputAndHidesPrivateThreads(t *testing.T) {
	t.Parallel()
	s := start(t)
	guest := newBrowser(t, s.root)
	guest.request(t, "POST", "/api/threads", s.thread(), 401)
	b := s.signedIn(t, s.data.Author)
	for _, mutate := range []func(*api.NewThread){
		func(p *api.NewThread) { p.CommandID = uuid.Nil },
		func(p *api.NewThread) { p.Title = "\t" },
		func(p *api.NewThread) { p.Body = "" },
		func(p *api.NewThread) { p.Visibility = "all" },
	} {
		invalid := s.thread()
		mutate(&invalid)
		b.request(t, "POST", "/api/threads", invalid, 400)
	}
	b.request(t, "POST", "/api/threads", map[string]any{"actor": map[string]string{"kind": "admin"}}, 400)
	s.assertPublished(t, 2)
	in := s.thread()
	in.Visibility = api.Owner
	data, _ := b.request(t, "POST", "/api/threads", in, 201)
	var ref api.Reference
	if err := json.Unmarshal(data, &ref); err != nil {
		t.Fatal(err)
	}
	path := "/api/threads/" + ref.ID.String()
	b.request(t, "GET", path, nil, 200)
	s.signedIn(t, s.data.Reader).request(t, "GET", path, nil, 404)
	s.assertPublished(t, 3)
}
