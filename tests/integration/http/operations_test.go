package http_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/operations/overview"
	"github.com/campusos/CampusOS/internal/platform/observability/trace"
	"github.com/campusos/CampusOS/internal/platform/version"
)

func TestOperatorOverview(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	const path = "/api/admin/operations"
	guest := newBrowser(t, s.root)
	guest.request(t, "GET", path, nil, 401)
	user := s.signedIn(t, s.data.Author)
	user.request(t, "GET", path, nil, 401)
	admin := s.owner(t)
	reviewer := s.withReviewer(t, admin)
	reviewer.request(t, "GET", path, nil, 403)
	thread := s.thread()
	user.request(t, "POST", "/api/threads", thread, 201)
	user.request(t, "GET", "/api/threads/"+s.data.Private.ID.String(), nil, 200)
	s.exec(t, `INSERT INTO assets.inspections(checked_at,examined,missing,corrupt,untracked,quota_drift,pending,broken_bindings)
 VALUES (now()-interval '1 day',1,1,0,0,0,0,0),(now(),19,0,1,2,0,0,3)`)
	s.exec(t, `WITH e AS (
 INSERT INTO events.outbox(name,schema_version,resource_id,resource_version,correlation_id,occurred_at)
 SELECT 'knowledge.material.changed',1,gen_random_uuid(),1,gen_random_uuid(),now()-interval '10 minutes' FROM generate_series(1,4)
 RETURNING event_id
 ), numbered AS (SELECT event_id,row_number() OVER () AS i FROM e)
 INSERT INTO events.deliveries(event_id,consumer,state,attempts,reason,completed_at)
 SELECT event_id,'connectors',(ARRAY['ready','leased','dead','done'])[i],(ARRAY[1,1,4,1])[i],
 CASE WHEN i=3 THEN 'failed' ELSE '' END,CASE WHEN i=4 THEN now() END FROM numbered`)
	raw, _ := admin.request(t, "GET", path, nil, 200)
	var v overview.Summary
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	if v.Workers || v.Instance.ID == uuid.Nil || v.Instance.Epoch == uuid.Nil || v.Instance.State != "active" || v.Instance.Restored || v.Instance.Migration < 31 || v.AsOf.Before(v.Instance.ChangedAt) || v.Pool.Max != 8 || v.Pool.Acquires < 1 || v.Version != version.Display || v.Revision != version.Revision || v.Window != trace.Window {
		t.Fatalf("incorrect instance or pool summary %+v", v)
	}
	if !v.Assets.Enabled || !v.Assets.Available || len(v.Assets.Latest) != 1 || v.Assets.Latest[0].Examined != 19 || v.Assets.Latest[0].BrokenBindings != 3 || v.Inference.Enabled {
		t.Fatal(v.Assets, v.Inference)
	}
	found := false
	for _, q := range v.Queues {
		if q.Consumer == "connectors" {
			found = true
			if q.Ready != 1 || q.Leased != 1 || q.Dead != 1 || q.Retried != 1 || q.OldestSeconds < 599 {
				t.Fatal(q)
			}
		}
	}
	if !found {
		t.Fatal("missing queue")
	}
	found = false
	for _, r := range v.Requests {
		if r.Operation == "operations.overview" {
			found = true
			if r.Samples != 3 || r.ClientErrors != 3 || r.ServerErrors != 0 || r.SQLCount < 1 || r.P95US < r.P50US {
				t.Fatal(r)
			}
		}
	}
	if !found {
		t.Fatal("missing authorization failures")
	}
	for _, private := range []string{thread.CommandID.String(), thread.Title, s.data.Private.ID.String(), s.data.Admin.Account.ID.String(), s.data.Reader.Account.ID.String(), s.data.Author.Password, "/api/", "postgres://", "@localhost", "/tmp/"} {
		if bytes.Contains(raw, []byte(private)) {
			t.Fatal("sensitive information in overview")
		}
	}
	s.exec(t, "UPDATE identity.role_bindings SET active=false WHERE role='owner'")
	admin.request(t, "GET", path, nil, 403)
}
