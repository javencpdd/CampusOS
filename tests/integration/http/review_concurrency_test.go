package http_test

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
)

func sendDecision(t *testing.T, b browser, path string, d api.Decision, start <-chan struct{}) <-chan int {
	t.Helper()
	return sendCommand(t, b, "POST", path, d, start)
}

func TestOnlyOneDispositionWins(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	reviewer := s.withReviewer(t, owner)
	reporter := s.signedIn(t, s.data.Reader)
	v := response[api.Version](t, reporter, "POST", "/api/reports", s.report(), 201)
	path := "/api/admin/review/cases/" + v.ID.String() + "/decisions"
	start := make(chan struct{})
	a := sendDecision(t, owner, path, decision(v, 1, "dismiss"), start)
	b := sendDecision(t, reviewer, path, decision(v, 1, "withdraw"), start)
	close(start)
	first, second := <-a, <-b
	got := []int{first, second}
	slices.Sort(got)
	if !slices.Equal(got, []int{200, 409}) {
		t.Fatal(got)
	}
	want := 200
	if second == 200 {
		want = 404
	}
	reporter.request(t, "GET", "/api/threads/"+s.data.Shared.ID.String(), nil, want)
	s.countDecision(t, v.ID, 1)
}

func (s instance) countDecision(t *testing.T, id uuid.UUID, n int) {
	t.Helper()
	for _, query := range []string{
		"SELECT count(*) FROM moderation.actions WHERE case_id=$1",
		"SELECT count(*) FROM events.outbox WHERE resource_id=$1 AND name='moderation.case.decided'",
		"SELECT count(*) FROM audit.entries WHERE resource_id=$1 AND action='moderation.decide'",
		"SELECT count(*) FROM commands.receipts WHERE resource_id=$1 AND operation='moderation.decide'",
	} {
		var count int
		if err := s.pool.QueryRow(t.Context(), query, id).Scan(&count); err != nil || count != n {
			t.Fatalf("%s: %d %v", query, count, err)
		}
	}
}

func TestRevocationCommitsWhileDecisionIsWaiting(t *testing.T) {
	t.Parallel()
	s := start(t)
	b := s.owner(t)
	reviewer := s.withReviewer(t, b)
	u := s.signedIn(t, s.data.Reader)
	v := response[api.Version](t, u, "POST", "/api/reports", s.report(), 201)
	path := "/api/admin/review/cases/" + v.ID.String() + "/decisions"
	grant := s.grant(identity.Reviewer)
	grant.Active = false
	grant.ExpectedRevision = 1
	// Hold the row in an uncommitted transaction. Synchronize with a genuine
	// lock wait instead of guessing how long it takes HTTP to reach the query.
	ctx := t.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	var pid int
	if err = tx.QueryRow(ctx, `UPDATE identity.role_bindings SET active=false,revision=revision+1
 WHERE role='reviewer' AND board_id=$1 RETURNING pg_backend_pid()`, grant.BoardID).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	d := decision(v, 1, "withdraw")
	pending := sendDecision(t, reviewer, path, d, nil)
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for waiting := false; !waiting; {
		select {
		case status := <-pending:
			t.Fatalf("decision did not wait for the grant: %d", status)
		case <-deadline.C:
			t.Fatal("grant lock was never observed")
		case <-tick.C:
			err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE datname=current_database()
   AND $1=ANY(pg_blocking_pids(pid)))`, pid).Scan(&waiting)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if status := <-pending; status != 403 {
		t.Fatal(status)
	}
	s.countDecision(t, v.ID, 0)
	u.request(t, "GET", "/api/threads/"+s.data.Shared.ID.String(), nil, 200)
	reviewer.request(t, "POST", path, d, 403)
	grant.Active = true
	grant.ExpectedRevision = 2
	b.request(t, "PUT", "/api/admin/roles", grant, 200)
	reviewer.request(t, "POST", path, d, 200)
	grant.Active = false
	grant.CommandID = uuid.New()
	grant.ExpectedRevision = 3
	b.request(t, "PUT", "/api/admin/roles", grant, 200)
	reviewer.request(t, "POST", path, d, 403)
	s.countDecision(t, v.ID, 1)
}

func TestWithdrawalFailureRollsBackAllOwners(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	reader := s.signedIn(t, s.data.Reader)
	v := response[api.Version](t, reader, "POST", "/api/reports", s.report(), 201)
	d := decision(v, 1, "withdraw")
	path := "/api/admin/review/cases/" + v.ID.String()
	for _, fault := range []struct{ table, check string }{
		{"moderation.actions", "false"},
		{"audit.entries", "action<>'moderation.decide'"},
		{"events.outbox", "name<>'community.thread.withdrawn'"},
		{"events.outbox", "name<>'moderation.case.decided'"},
		{"commands.receipts", "operation<>'moderation.decide'"},
	} {
		s.exec(t, "ALTER TABLE "+fault.table+" ADD CONSTRAINT injected_failure CHECK("+fault.check+") NOT VALID")
		owner.request(t, "POST", path+"/decisions", d, 503)
		s.exec(t, "ALTER TABLE "+fault.table+" DROP CONSTRAINT injected_failure")
		if detail := response[api.Detail](t, owner, "GET", path, nil, 200); detail.Case.State != api.Pending || detail.Case.Version != v || detail.CurrentRevision != 1 || len(detail.History) > 0 {
			t.Fatalf("state escaped %s", fault.table)
		}
		s.countDecision(t, v.ID, 0)
		reader.request(t, "GET", "/api/threads/"+s.data.Shared.ID.String(), nil, 200)
		var count int
		if err := s.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM audit.entries WHERE action='community.withdrawThread')+
 (SELECT count(*) FROM events.outbox WHERE name='community.thread.withdrawn')`).Scan(&count); err != nil || count != 0 {
			t.Fatal(count, err)
		}
	}
	owner.request(t, "POST", path+"/decisions", d, 200)
	s.countDecision(t, v.ID, 1)
	reader.request(t, "GET", "/api/threads/"+s.data.Shared.ID.String(), nil, 404)
}
