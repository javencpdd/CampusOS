package http_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community"
	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/identity"
	"github.com/campusos/CampusOS/internal/domains/knowledge"
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
)

const indexAdmin = libraryAdmin + "/index"

func (s instance) indexWorker() events.Worker {
	d := db.New(s.pool)
	accounts := identity.New(d)
	return knowledge.New(d, accounts, community.New(d, accounts), nil).Worker()
}
func (s instance) drainIndex(t *testing.T) {
	t.Helper()
	w := s.indexWorker()
	for range 300 {
		err := w.Once(t.Context())
		if errors.Is(err, events.ErrEmpty) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("index worker did not drain")
}

func (s instance) indexed(t *testing.T, kind string, want int) {
	t.Helper()
	var count int
	err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM knowledge.search_items WHERE kind=$1", kind).Scan(&count)
	if err != nil || count != want {
		t.Fatalf("%s got %d expected %d (%v)", kind, count, want, err)
	}
}

func TestKnowledgeIndexLifecycle(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	owner := s.owner(t)
	reader := s.signedIn(t, s.data.Reader)
	reader.request(t, "GET", indexAdmin, nil, 401)
	reader.request(t, "POST", indexAdmin, api.Rebuild{CommandID: uuid.New(), Kind: "material"}, 401)
	owner.request(t, "POST", indexAdmin, api.Rebuild{CommandID: uuid.New(), Kind: "document"}, 400)
	c := response[api.Reference](t, owner, "POST", collections, grouping("campus"), 201)
	in := release(c)
	v := response[api.Reference](t, owner, "POST", materials, in, 201)
	draft := release(c)
	draft.Action = "draft"
	owner.request(t, "POST", materials, draft, 201)
	s.indexed(t, "thread", 0)
	s.indexed(t, "material", 0)
	s.drainIndex(t)
	s.indexed(t, "thread", 1)
	s.indexed(t, "material", 1)
	var visible uuid.UUID
	if err := s.pool.QueryRow(t.Context(), "SELECT source_id FROM knowledge.search_items WHERE kind='thread'").Scan(&visible); err != nil || visible != s.data.Shared.ID {
		t.Fatal("author-only indexed", visible, err)
	}

	toggle := func(rev int64, on bool) {
		edit := forum.EditBoard{CommandID: uuid.New(), ExpectedRevision: rev, Name: "活动", Enabled: on}
		owner.request(t, "PUT", "/api/admin/boards/"+s.data.Board.ID.String(), edit, 200)
		group := grouping("campus")
		group.Enabled = on
		group.Change = libraryChange(rev)
		owner.request(t, "PUT", collections+"/"+c.ID.String(), group, 200)
		s.drainIndex(t)
	}
	toggle(1, false)
	s.indexed(t, "material", 0)
	s.indexed(t, "thread", 0)
	toggle(2, true)
	s.indexed(t, "material", 1)
	s.indexed(t, "thread", 1)
	c.Revision = 3
	owner.request(t, "POST", materials+"/"+v.ID.String()+"/withdraw", api.Withdraw{Change: libraryChange(1), Collection: c}, 200)
	s.drainIndex(t)
	s.indexed(t, "material", 0)
	// Even an old publication arriving after withdrawal cannot restore it.
	s.exec(t, `UPDATE events.deliveries SET state='ready',completed_at=NULL,available_at=now() WHERE consumer='knowledge'
 AND event_id IN (SELECT event_id FROM events.outbox WHERE name='knowledge.material.changed' AND resource_id=$1 AND resource_version=1)`, v.ID)
	s.drainIndex(t)
	s.indexed(t, "material", 0)
}

func TestKnowledgeIndexRebuildPagesAndLeases(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	owner := s.owner(t)
	c := response[api.Reference](t, owner, "POST", collections, grouping("public"), 201)
	for range 37 {
		owner.request(t, "POST", materials, release(c), 201)
	}
	s.drainIndex(t)
	s.indexed(t, "material", 37)
	s.exec(t, "DELETE FROM knowledge.search_items WHERE kind='material'")
	request := api.Rebuild{CommandID: uuid.New(), Kind: "material"}
	if statuses := simultaneous(t, owner, "POST", indexAdmin, request, request); !slices.Equal(statuses, []int{201, 201}) {
		t.Fatal(statuses)
	}
	first := response[api.Reference](t, owner, "POST", indexAdmin, request, 201)
	w := s.indexWorker()
	old, err := events.Claim(t.Context(), w.Database, "knowledge")
	if err != nil {
		t.Fatal(err)
	}
	restart := api.Rebuild{CommandID: uuid.New(), Kind: "material"}
	next := response[api.Reference](t, owner, "POST", indexAdmin, restart, 201)
	if next.ID != first.ID || next.Revision != first.Revision+1 {
		t.Fatal(next)
	}
	if err = events.Complete(t.Context(), w.Database, old, w.Handle); err != nil {
		t.Fatal(err)
	}
	s.indexed(t, "material", 0)
	// A receipt failure rolls back index changes, progress and continuation.
	s.exec(t, "ALTER TABLE events.deliveries ADD CONSTRAINT block_done CHECK (state<>'done') NOT VALID")
	if err = w.Once(t.Context()); err == nil {
		t.Fatal("expected failed receipt")
	}
	s.indexed(t, "material", 0)
	s.exec(t, "ALTER TABLE events.deliveries DROP CONSTRAINT block_done")
	s.exec(t, "UPDATE events.deliveries SET available_at=now() WHERE state='ready' AND consumer='knowledge'")
	if err = w.Once(t.Context()); err != nil {
		t.Fatal(err)
	}
	s.indexed(t, "material", 32)
	status := func() api.Progress {
		t.Helper()
		got := response[api.IndexStatus](t, owner, "GET", indexAdmin, nil, 200)
		if len(got.Runs) != 1 || got.PendingScopes != 0 {
			t.Fatal(got)
		}
		return got.Runs[0]
	}
	if run := status(); run.Processed != 32 || run.Finished {
		t.Fatal(run)
	}
	s.drainIndex(t)
	if run := status(); run.Processed != 37 || !run.Finished {
		t.Fatal(run)
	}
	s.indexed(t, "material", 37)
}
