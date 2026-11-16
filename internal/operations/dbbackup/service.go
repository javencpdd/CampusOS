package dbbackup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"sync"
	"time"

	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	"github.com/campusos/CampusOS/internal/platform/reliability"
	"github.com/campusos/CampusOS/pkg/storagepaths"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Snapshot struct {
	Available      bool      `json:"available"`
	Policy         Policy    `json:"policy"`
	Status         Status    `json:"status"`
	Latest         *Manifest `json:"latest"`
	Previous       *Manifest `json:"previous"`
	SchedulePaused bool      `json:"schedule_paused"`
}
type RunRequest struct {
	Revision   string `json:"revision"`
	RequestKey string `json:"request_key"`
}
type ExportRequest struct {
	Slot  string `json:"slot"`
	JobID string `json:"job_id"`
}
type Service struct {
	mu            sync.Mutex
	files         *Files
	dumper        Dumper
	admins        identityport.AdminExecutionAuthorityReader
	approvals     identityport.AdminDatabaseBackupApprovalReader
	reliable      *reliability.Service
	lease         func(context.Context) (*leaseGuard, error)
	epoch         func(context.Context) (string, error)
	now           func() time.Time
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup
	busy, closing bool
}

func NewPostgres(ctx context.Context, pool *pgxpool.Pool, dsn, directory string, admins identityport.AdminExecutionAuthorityReader, reliable *reliability.Service, layouts ...storagepaths.Layout) *Service {
	worker, cancel := context.WithCancel(context.Background())
	s := &Service{admins: admins, reliable: reliable, now: time.Now, ctx: worker, cancel: cancel}
	s.approvals, _ = admins.(identityport.AdminDatabaseBackupApprovalReader)
	if pool == nil || s.approvals == nil || reliable == nil {
		return s
	}
	layout := storagepaths.FromEnvironment()
	if len(layouts) > 0 {
		layout = layouts[0]
	}
	if layout.ValidateBackupDirectory(directory) != nil {
		return s
	}
	d, e := NewPostgreSQLDumper(ctx, pool, dsn)
	if e != nil {
		return s
	}
	f, e := NewFiles(directory)
	if e != nil {
		return s
	}
	s.files, s.dumper, s.lease, s.epoch = f, d, postgresLease(pool), postgresEpoch(pool)
	return s
}
func (s *Service) available() bool {
	return s.files != nil && s.dumper != nil && s.lease != nil && s.epoch != nil && s.approvals != nil && !s.closing
}
func (s *Service) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.available() {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.tick()
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-s.ctx.Done():
				return
			case <-ticker.C:
				s.tick()
			}
		}
	}()
}
func (s *Service) Close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.closing = true
	s.cancel()
	s.mu.Unlock()
	s.wg.Wait()
	if s.files != nil {
		s.files.Close()
	}
}
func (s *Service) authority(ctx context.Context, resolve identityport.SessionPrincipalResolver, code string, lock bool) (identityport.AdminExecutionAuthority, error) {
	var zero identityport.AdminExecutionAuthority
	if s == nil || s.admins == nil || s.reliable == nil {
		return zero, ErrUnavailable
	}
	q := identityport.AdminExecutionQuery{PermissionCode: "platform.database_backup." + code, Scope: identityport.PolicyResourceRef{Kind: "platform.database_backup", ID: "current"}}
	a, e := s.admins.LoadAdminExecutionAuthority(ctx, q, resolve, lock)
	if e != nil {
		return zero, e
	}
	if code != "read" && (!a.Principal.SatisfiesAdminMFARequirement() || !a.Principal.AdminMFAOptional && a.ExpiresAtMS <= s.now().UnixMilli()) {
		return zero, ErrMFA
	}
	if !a.Allowed || a.Query != q || a.ExpiresAtMS <= s.now().UnixMilli() || identityport.CheckAdminExecutionAuthority(a, a) != nil {
		return zero, ErrDenied
	}
	return a, nil
}
func (s *Service) recheck(ctx context.Context, resolve identityport.SessionPrincipalResolver, a identityport.AdminExecutionAuthority) error {
	code := a.Query.PermissionCode[len("platform.database_backup."):]
	current, e := s.authority(ctx, resolve, code, true)
	if e != nil {
		return e
	}
	return identityport.CheckAdminExecutionAuthority(a, current)
}
func (s *Service) snapshot() (Snapshot, error) {
	out := Snapshot{Available: s.available(), Policy: defaultPolicy()}
	if !out.Available {
		return out, nil
	}
	p, e := s.files.policy()
	if e != nil {
		return out, ErrUnavailable
	}
	status, e := s.files.status()
	if e != nil {
		return out, ErrUnavailable
	}
	out.Policy, out.Status = p, status
	out.Latest, out.Previous = s.files.Info("latest"), s.files.Info("previous")
	out.SchedulePaused = p.Mode != "manual" && status.Error == "approval_required"
	return out, nil
}
func (s *Service) Read(ctx context.Context, resolve identityport.SessionPrincipalResolver) (Snapshot, error) {
	a, e := s.authority(ctx, resolve, "read", false)
	if e != nil {
		return Snapshot{}, e
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var out Snapshot
	e = s.reliable.CheckedRead(ctx, func(tx context.Context) error {
		if e := s.recheck(tx, resolve, a); e != nil {
			return e
		}
		var e error
		out, e = s.snapshot()
		return e
	})
	return out, e
}
func (s *Service) intent(ctx context.Context, code, actorType, actorID, revision, job string, check func(context.Context) error) error {
	event, e := reliability.NewEvent("platform.database_backup.intent", "database_backup", revision, map[string]any{"operation": code, "policy_revision": revision, "job_id": job})
	if e != nil {
		return ErrUnavailable
	}
	return s.reliable.Execute(ctx, reliability.Command{Code: "platform.database_backup." + code, ActorType: actorType, ActorID: actorID, ResourceType: "database_backup", ResourceID: "current", PermissionCode: "platform.database_backup.manage", Event: &event}, check)
}
func (s *Service) Update(ctx context.Context, resolve identityport.SessionPrincipalResolver, input Policy) (Snapshot, error) {
	if ValidatePolicy(input) != nil {
		return Snapshot{}, ErrInvalid
	}
	a, e := s.authority(ctx, resolve, "manage", false)
	if e != nil {
		return Snapshot{}, e
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.available() {
		return Snapshot{}, ErrUnavailable
	}
	if s.busy {
		return Snapshot{}, ErrConflict
	}
	release, e := s.lease(ctx)
	if e != nil {
		return Snapshot{}, e
	}
	defer release.release()
	p, e := s.files.policy()
	if e != nil {
		return Snapshot{}, ErrUnavailable
	}
	if p.Revision != input.Revision {
		return Snapshot{}, ErrConflict
	}
	check := func(tx context.Context) error {
		if e := release.check(tx); e != nil {
			return e
		}
		return s.recheck(tx, resolve, a)
	}
	if e = s.intent(ctx, "policy.intent", "admin", a.Principal.Actor.ID, p.Revision, "", check); e != nil {
		return Snapshot{}, e
	}
	e = s.reliable.CheckedRead(ctx, func(tx context.Context) error {
		if e := check(tx); e != nil {
			return e
		}
		proof, e := s.approvals.DatabaseBackupApproval(tx, a.Principal.Actor.ID, true)
		if e != nil {
			return ErrDenied
		}
		epoch, e := s.epoch(tx)
		if e != nil {
			return ErrUnavailable
		}
		input.Revision, input.Owner, input.Approval, input.Epoch = randomID(), a.Principal.Actor.ID, proof, epoch
		status, e := s.files.status()
		if e != nil {
			return ErrUnavailable
		}
		status.Running = false
		status.NextRun = nextRun(input, s.now())
		status.Error = ""
		status.PolicyRevision = input.Revision
		// A crash between the two atomic files only delays the next schedule.
		if e = s.files.saveStatus(status); e != nil {
			return ErrUnavailable
		}
		return s.files.savePolicy(input)
	})
	if e != nil {
		return Snapshot{}, e
	}
	return s.snapshot()
}
func requestHash(actor, key string) string {
	b := sha256.Sum256([]byte(actor + "\x00" + key))
	return hex.EncodeToString(b[:])
}
func (s *Service) Run(ctx context.Context, resolve identityport.SessionPrincipalResolver, input RunRequest) (Snapshot, error) {
	if !hexValue(input.RequestKey, 16) || len(input.Revision) > 64 {
		return Snapshot{}, ErrInvalid
	}
	a, e := s.authority(ctx, resolve, "manage", false)
	if e != nil {
		return Snapshot{}, e
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.available() {
		return Snapshot{}, ErrUnavailable
	}
	p, e := s.files.policy()
	if e != nil {
		return Snapshot{}, ErrUnavailable
	}
	if p.Revision != input.Revision {
		return Snapshot{}, ErrConflict
	}
	status, e := s.files.status()
	if e != nil {
		return Snapshot{}, ErrUnavailable
	}
	key := requestHash(a.Principal.Actor.ID, input.RequestKey)
	if status.RequestKey == key {
		return s.snapshot()
	}
	if s.busy {
		return Snapshot{}, ErrConflict
	}
	release, e := s.lease(ctx)
	if e != nil {
		return Snapshot{}, e
	}
	check := func(tx context.Context) error {
		if e := release.check(tx); e != nil {
			return e
		}
		return s.recheck(tx, resolve, a)
	}
	if e = s.accept(ctx, p, status, "manual", key, "admin", a.Principal.Actor.ID, check, release); e != nil {
		release.release()
		return Snapshot{}, e
	}
	return s.snapshot()
}
func (s *Service) approval(ctx context.Context, p Policy, lock bool) error {
	if p.Owner == "" || p.Approval == "" {
		return ErrDenied
	}
	proof, e := s.approvals.DatabaseBackupApproval(ctx, p.Owner, lock)
	if e != nil || proof != p.Approval {
		return ErrDenied
	}
	epoch, e := s.epoch(ctx)
	if e != nil {
		return ErrUnavailable
	}
	if epoch != p.Epoch {
		return ErrDenied
	}
	return nil
}
func (s *Service) accept(ctx context.Context, p Policy, status Status, trigger, key, actorType, actor string, check func(context.Context) error, release *leaseGuard) error {
	job := randomID()
	if e := s.intent(ctx, "run.intent", actorType, actor, p.Revision, job, check); e != nil {
		return e
	}
	now := s.now().UTC()
	status.Running, status.JobID, status.Trigger, status.RequestKey = true, job, trigger, key
	status.LastAttempt, status.NextRun, status.Error, status.PolicyRevision = &now, nextRun(p, now), "", p.Revision
	if e := s.reliable.CheckedRead(ctx, func(tx context.Context) error {
		if e := check(tx); e != nil {
			return e
		}
		return s.files.saveStatus(status)
	}); e != nil {
		return e
	}
	s.busy = true
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer release.release()
		s.execute(p, status, actorType, actor, check, release)
	}()
	return nil
}
func (s *Service) execute(p Policy, status Status, actorType, actor string, check func(context.Context) error, guard *leaseGuard) {
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Minute)
	defer cancel()
	name := ".dump-" + randomID()
	dump, e := s.files.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if e == nil {
		defer s.files.root.Remove(name)
		defer dump.Close()
	}
	var manifest Manifest
	if e == nil {
		e = s.reliable.CheckedRead(ctx, check)
	}
	if e == nil {
		manifest, e = s.dumper.Dump(ctx, dump)
	}
	var candidate *preparedArchive
	if e == nil {
		manifest.JobID, manifest.CreatedAt = status.JobID, s.now().UTC()
		candidate, e = s.files.prepare(ctx, dump, manifest)
		if e == nil {
			defer s.files.root.Remove(candidate.name)
		}
	}
	if e == nil {
		e = s.intent(ctx, "publish.intent", actorType, actor, p.Revision, status.JobID, check)
	}
	if e == nil {
		e = s.reliable.CheckedRead(ctx, func(tx context.Context) error {
			if e := check(tx); e != nil {
				return e
			}
			current, e := s.files.policy()
			if e != nil || current.Revision != p.Revision {
				return ErrConflict
			}
			currentStatus, e := s.files.status()
			if e != nil || !currentStatus.Running || currentStatus.JobID != status.JobID {
				return ErrConflict
			}
			return s.files.install(candidate)
		})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.busy = false
	status.Running = false
	if e == nil {
		status.LastSuccess = &manifest.CreatedAt
		status.Error = ""
	} else {
		status.Error = "backup_failed"
		if errors.Is(e, ErrDenied) || errors.Is(e, identityport.ErrPolicyFactsChanged) {
			status.Error = "authorization_changed"
			if status.Trigger == "scheduled" {
				status.Error = "approval_required"
				status.NextRun = nil
			}
		}
		if ctx.Err() != nil {
			status.Error = "interrupted"
		}
		// Publication can succeed before a directory sync or status write fails.
		// Match the archive's job ID so the UI never labels that as no backup.
		if m := s.files.Info("latest"); m != nil && m.JobID == status.JobID {
			status.LastSuccess = &m.CreatedAt
			status.Error = "publication_unconfirmed"
		}
	}
	writeCtx, writeCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer writeCancel()
	current, e := s.files.status()
	if e == nil && current.JobID == status.JobID && guard.check(writeCtx) == nil {
		_ = s.files.saveStatus(status)
	}
}
func (s *Service) tick() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.available() || s.busy {
		return
	}
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
	defer cancel()
	release, e := s.lease(ctx)
	if e != nil {
		return
	}
	owned := true
	defer func() {
		if owned {
			release.release()
		}
	}()
	if e := release.check(ctx); e != nil {
		return
	}
	saveStatus := func(status Status) error {
		if e := release.check(ctx); e != nil {
			return e
		}
		return s.files.saveStatus(status)
	}
	if e := s.files.cleanPending(); e != nil {
		return
	}
	p, e := s.files.policy()
	if e != nil {
		return
	}
	status, e := s.files.status()
	if e != nil {
		return
	}
	if status.Running {
		status.Running = false
		status.Error = "interrupted"
		if m := s.files.Info("latest"); m != nil && m.JobID == status.JobID {
			status.LastSuccess = &m.CreatedAt
			status.Error = "publication_unconfirmed"
		}
		if saveStatus(status) != nil {
			return
		}
	}
	if status.PolicyRevision != p.Revision {
		status.PolicyRevision = p.Revision
		status.NextRun = nextRun(p, s.now())
		status.Error = ""
		if saveStatus(status) != nil {
			return
		}
	}
	if p.Mode == "manual" {
		return
	}
	if status.Error == "approval_required" {
		return
	}
	check := func(tx context.Context) error {
		if e := release.check(tx); e != nil {
			return e
		}
		return s.approval(tx, p, true)
	}
	if e = s.reliable.CheckedRead(ctx, check); e != nil {
		status.Error = "approval_required"
		status.NextRun = nil
		_ = saveStatus(status)
		return
	}
	if status.NextRun == nil {
		status.NextRun = nextRun(p, s.now())
		_ = saveStatus(status)
		return
	}
	if status.NextRun.After(s.now()) {
		return
	}
	if e = s.accept(ctx, p, status, "scheduled", "", "system", "database-backup-scheduler", check, release); e == nil {
		owned = false
	} else {
		status.Error = "start_failed"
		status.NextRun = nextRun(p, s.now())
		_ = saveStatus(status)
	}
}

func (s *Service) OpenExport(ctx context.Context, resolve identityport.SessionPrincipalResolver, input ExportRequest) (*os.File, func(context.Context) error, error) {
	if _, e := slotName(input.Slot); e != nil || !hexValue(input.JobID, 16) {
		return nil, nil, ErrInvalid
	}
	a, e := s.authority(ctx, resolve, "export", false)
	if e != nil {
		return nil, nil, e
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.available() {
		return nil, nil, ErrUnavailable
	}
	check := func(tx context.Context) error { return s.recheck(tx, resolve, a) }
	event, e := reliability.NewEvent("platform.database_backup.export.intent", "database_backup", input.JobID, map[string]any{"slot": input.Slot, "job_id": input.JobID})
	if e != nil {
		return nil, nil, ErrUnavailable
	}
	e = s.reliable.Execute(ctx, reliability.Command{Code: "platform.database_backup.export.intent", ActorType: "admin", ActorID: a.Principal.Actor.ID, ResourceType: "database_backup", ResourceID: input.JobID, PermissionCode: "platform.database_backup.export", Event: &event}, check)
	if e != nil {
		return nil, nil, e
	}
	var file *os.File
	e = s.reliable.CheckedRead(ctx, func(tx context.Context) error {
		if e := check(tx); e != nil {
			return e
		}
		var e error
		file, e = s.files.OpenArchive(input.Slot)
		if e != nil {
			return ErrUnavailable
		}
		m, e := ReadManifest(file)
		if e != nil || m.JobID != input.JobID {
			file.Close()
			file = nil
			return ErrConflict
		}
		return nil
	})
	if e != nil {
		return nil, nil, e
	}
	return file, func(ctx context.Context) error { return s.reliable.CheckedRead(ctx, check) }, nil
}
