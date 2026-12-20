package dbbackup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	"github.com/campusos/CampusOS/internal/platform/reliability"
	"github.com/campusos/CampusOS/internal/platform/transaction"
)

type fakeAuthority struct {
	proof  atomic.Value
	denied atomic.Bool
	mfa    bool
	user   bool
}

func (f *fakeAuthority) LoadAdminExecutionAuthority(ctx context.Context, q identityport.AdminExecutionQuery, resolve identityport.SessionPrincipalResolver, lock bool) (identityport.AdminExecutionAuthority, error) {
	if q.Validate() != nil || lock && !transaction.Active(ctx) {
		return identityport.AdminExecutionAuthority{}, ErrDenied
	}
	p, e := resolve(ctx)
	if e != nil {
		return identityport.AdminExecutionAuthority{}, e
	}
	return identityport.AdminExecutionAuthority{Principal: p, Query: q, Allowed: !f.denied.Load(), ExpiresAtMS: time.Now().Truncate(time.Hour).Add(3 * time.Hour).UnixMilli(), Binding: f.proof.Load()}, nil
}
func (f *fakeAuthority) DatabaseBackupApproval(ctx context.Context, id string, lock bool) (string, error) {
	if id != "22001" || f.denied.Load() || lock && !transaction.Active(ctx) {
		return "", ErrDenied
	}
	return f.proof.Load().(string), nil
}

type fakeDumper struct {
	calls            atomic.Int32
	fail             atomic.Bool
	entered, release chan struct{}
}

func (d *fakeDumper) Dump(ctx context.Context, out *os.File) (Manifest, error) {
	d.calls.Add(1)
	if d.entered != nil {
		close(d.entered)
		select {
		case <-d.release:
		case <-ctx.Done():
			return Manifest{}, ctx.Err()
		}
	}
	if d.fail.Load() {
		return Manifest{}, ErrUnavailable
	}
	body := []byte("owned-database-fixture")
	out.Write(body)
	h := sha256.Sum256(body)
	return Manifest{Contract: "campusos.database-backup/v1", Scope: "database-only", DumpBytes: int64(len(body)), DumpSHA256: hex.EncodeToString(h[:]), SchemaSHA256: strings.Repeat("a", 64), PostgreSQLMajor: 16}, nil
}

type failAudit struct{ *reliability.MemoryStore }

func (f failAudit) RecordCommandAudit(context.Context, reliability.CommandAudit) error {
	return errors.New("private audit failure")
}
func backupFixture(t *testing.T) (*Service, identityport.SessionPrincipalResolver, *fakeAuthority, *fakeDumper, *reliability.MemoryStore) {
	t.Helper()
	files, e := NewFiles(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	a := &fakeAuthority{}
	a.proof.Store("current-proof")
	d := &fakeDumper{}
	store := reliability.NewMemoryStore()
	ctx, cancel := context.WithCancel(context.Background())
	var lease sync.Mutex
	s := &Service{files: files, dumper: d, admins: a, approvals: a, reliable: reliability.NewService(transaction.NewMemory(), store), now: time.Now, ctx: ctx, cancel: cancel, epoch: func(context.Context) (string, error) { return "original", nil }, lease: func(context.Context) (*leaseGuard, error) {
		if !lease.TryLock() {
			return nil, ErrConflict
		}
		return &leaseGuard{release: lease.Unlock, check: func(ctx context.Context) error { return ctx.Err() }}, nil
	}}
	t.Cleanup(s.Close)
	resolve := func(context.Context) (identityport.PrincipalContext, error) {
		actor, audience := "admin", "admin"
		if a.user {
			actor, audience = "user", "user"
		}
		return identityport.PrincipalContext{Contract: identityport.PrincipalContract, Actor: identityport.PrincipalRef{Kind: actor, ID: "22001"}, Audience: audience, AuthenticationStrength: "password", CredentialID: "33001", AdminMFAOptional: !a.mfa}, nil
	}
	return s, resolve, a, d, store
}
func TestManualJobsAreAuditedAndPreserveSuccessfulBackupOnFailure(t *testing.T) {
	s, resolve, _, d, store := backupFixture(t)
	ctx := context.Background()
	before, e := s.Read(ctx, resolve)
	if e != nil {
		t.Fatal(e)
	}
	key := randomID()
	if _, e = s.Run(ctx, resolve, RunRequest{before.Policy.Revision, key}); e != nil {
		t.Fatal(e)
	}
	s.wg.Wait()
	first := s.files.Info("latest")
	if first == nil {
		t.Fatal("manual backup missing")
	}
	if _, e = s.Run(ctx, resolve, RunRequest{before.Policy.Revision, key}); e != nil {
		t.Fatal(e)
	}
	s.wg.Wait()
	if d.calls.Load() != 1 {
		t.Fatal("replayed job ran again")
	}
	d.fail.Store(true)
	if _, e = s.Run(ctx, resolve, RunRequest{before.Policy.Revision, randomID()}); e != nil {
		t.Fatal(e)
	}
	s.wg.Wait()
	if s.files.Info("latest").JobID != first.JobID {
		t.Fatal("failed dump replaced last good")
	}
	status, _ := s.files.status()
	if status.Running || status.Error != "backup_failed" {
		t.Fatal("false success", status)
	}
	audits, total, e := store.ListCommandAudits(ctx, reliability.PageRequest{})
	if e != nil || total != 3 {
		t.Fatal("missing accepted/publish/failure-intent audits", total, e)
	}
	b, _ := json.Marshal(audits)
	if strings.Contains(string(b), "owned-database-fixture") {
		t.Fatal("table content leaked into audit")
	}
}
func TestPolicyCASAuditAndAdminBoundaries(t *testing.T) {
	for _, mode := range []string{"stale", "audit", "user", "mfa", "denied"} {
		t.Run(mode, func(t *testing.T) {
			s, resolve, a, d, store := backupFixture(t)
			p := defaultPolicy()
			p.Mode = "interval"
			switch mode {
			case "stale":
				p.Revision = "wrong"
			case "audit":
				s.reliable = reliability.NewService(transaction.NewMemory(), failAudit{store})
			case "user":
				a.user = true
			case "mfa":
				a.mfa = true
			case "denied":
				a.denied.Store(true)
			}
			if _, e := s.Update(context.Background(), resolve, p); e == nil {
				t.Fatal("invalid policy write accepted")
			}
			got, _ := s.files.policy()
			if got.Revision != "initial" || got.Mode != "manual" || d.calls.Load() != 0 {
				t.Fatal("denied request changed files")
			}
		})
	}
}
func TestScheduleRunsWithoutSessionAndPausesOnApprovalOrEpochChange(t *testing.T) {
	for _, mode := range []string{"current", "permission", "epoch"} {
		t.Run(mode, func(t *testing.T) {
			s, resolve, a, d, store := backupFixture(t)
			ctx := context.Background()
			p := defaultPolicy()
			p.Mode = "interval"
			p.IntervalMinutes = 60
			now := time.Now()
			s.now = func() time.Time { return now }
			out, e := s.Update(ctx, resolve, p)
			if e != nil {
				t.Fatal(e)
			}
			if out.Status.NextRun == nil {
				t.Fatal("no due time")
			}
			now = now.Add(61 * time.Minute)
			switch mode {
			case "permission":
				a.proof.Store("revoked-and-regranted")
			case "epoch":
				s.epoch = func(context.Context) (string, error) { return "restored", nil }
			}
			s.tick()
			s.wg.Wait()
			status, _ := s.files.status()
			if mode != "current" {
				if d.calls.Load() != 0 || status.Error != "approval_required" || status.NextRun != nil {
					t.Fatal("stale schedule ran", mode, status)
				}
				return
			}
			if d.calls.Load() != 1 || s.files.Info("latest") == nil || status.Trigger != "scheduled" {
				t.Fatal("due schedule did not run")
			}
			audits, _, _ := store.ListCommandAudits(ctx, reliability.PageRequest{})
			found := false
			for _, audit := range audits {
				if audit.CommandCode == "platform.database_backup.run.intent" {
					found = true
					if audit.ActorType != "system" || audit.ActorID != "database-backup-scheduler" {
						t.Fatal("scheduler fabricated admin session")
					}
				}
			}
			if !found {
				t.Fatal("scheduler audit missing")
			}
		})
	}
}
func TestRevocationDuringDumpCannotPublishOrChangePolicy(t *testing.T) {
	s, resolve, a, d, _ := backupFixture(t)
	first := publishSample(t, s.files, "last-good")
	d.entered, d.release = make(chan struct{}), make(chan struct{})
	if _, e := s.Run(context.Background(), resolve, RunRequest{"initial", randomID()}); e != nil {
		t.Fatal(e)
	}
	select {
	case <-d.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("dump did not start")
	}
	if _, e := s.Update(context.Background(), resolve, defaultPolicy()); !errors.Is(e, ErrConflict) {
		t.Fatal("changed policy during active job", e)
	}
	a.denied.Store(true)
	close(d.release)
	s.wg.Wait()
	if s.files.Info("latest").JobID != first.JobID {
		t.Fatal("revoked authority published dump")
	}
}
func TestExportPinsExactVersionAndRechecksRevocation(t *testing.T) {
	s, resolve, a, _, _ := backupFixture(t)
	first := publishSample(t, s.files, "first")
	if _, _, e := s.OpenExport(context.Background(), resolve, ExportRequest{"latest", randomID()}); !errors.Is(e, ErrConflict) {
		t.Fatal("stale version exported", e)
	}
	file, check, e := s.OpenExport(context.Background(), resolve, ExportRequest{"latest", first.JobID})
	if e != nil {
		t.Fatal(e)
	}
	defer file.Close()
	publishSample(t, s.files, "second")
	m, e := ReadManifest(file)
	if e != nil || m.JobID != first.JobID {
		t.Fatal("export descriptor changed after rotation")
	}
	a.denied.Store(true)
	if check(context.Background()) == nil {
		t.Fatal("revoked export continued")
	}
}

func TestLostLeaseCannotRewriteScheduleOrAnotherJobReceipt(t *testing.T) {
	s, resolve, _, d, _ := backupFixture(t)
	ctx := context.Background()
	p := defaultPolicy()
	p.Mode = "interval"
	if _, e := s.Update(ctx, resolve, p); e != nil {
		t.Fatal(e)
	}
	prior, _ := s.files.status()
	original := s.lease
	var lost atomic.Bool
	s.lease = func(ctx context.Context) (*leaseGuard, error) {
		g, e := original(ctx)
		if e != nil {
			return nil, e
		}
		check := g.check
		g.check = func(ctx context.Context) error {
			if lost.Load() {
				return ErrUnavailable
			}
			return check(ctx)
		}
		return g, nil
	}
	lost.Store(true)
	s.tick()
	after, _ := s.files.status()
	if after.Error != prior.Error || after.JobID != prior.JobID {
		t.Fatal("lost lease rewrote schedule")
	}
	lost.Store(false)
	d.entered, d.release = make(chan struct{}), make(chan struct{})
	policy, _ := s.files.policy()
	if _, e := s.Run(ctx, resolve, RunRequest{policy.Revision, randomID()}); e != nil {
		t.Fatal(e)
	}
	select {
	case <-d.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("dump did not start")
	}
	foreign, _ := s.files.status()
	foreign.JobID = randomID()
	s.files.saveStatus(foreign)
	lost.Store(true)
	close(d.release)
	s.wg.Wait()
	after, _ = s.files.status()
	if after.JobID != foreign.JobID || !after.Running || s.files.Info("latest") != nil {
		t.Fatal("lost lease overwrote another job")
	}
}
