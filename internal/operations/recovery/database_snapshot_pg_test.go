package recovery

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	repo "github.com/campusos/CampusOS/internal/modules/core/identity/repository"
	identityservice "github.com/campusos/CampusOS/internal/modules/core/identity/service"
	"github.com/campusos/CampusOS/internal/operations/dbbackup"
	"github.com/campusos/CampusOS/internal/platform/reliability"
	"github.com/campusos/CampusOS/internal/platform/transaction"
	"github.com/campusos/CampusOS/pkg/auth"
)

type snapshotAdmin struct{}

func (snapshotAdmin) DatabaseBackupApproval(context.Context, string, bool) (string, error) {
	return "owned-approval", nil
}
func (snapshotAdmin) LoadAdminExecutionAuthority(ctx context.Context, q identityport.AdminExecutionQuery, resolve identityport.SessionPrincipalResolver, lock bool) (identityport.AdminExecutionAuthority, error) {
	p, e := resolve(ctx)
	if e != nil {
		return identityport.AdminExecutionAuthority{}, e
	}
	return identityport.AdminExecutionAuthority{Principal: p, Query: q, Allowed: true, Binding: "owned-current-admin", ExpiresAtMS: time.Now().Truncate(time.Hour).Add(2 * time.Hour).UnixMilli()}, nil
}
func TestDatabaseSnapshotPostgresEmptyTargetAndQuarantine(t *testing.T) {
	dsn, targetDSN := os.Getenv("CAMPUSOS_DATABASE_BACKUP_TEST_DSN"), os.Getenv("CAMPUSOS_DATABASE_BACKUP_TARGET_DSN")
	if dsn == "" || targetDSN == "" {
		t.Skip("requires two explicitly owned PostgreSQL databases and matching pg_dump/pg_restore")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	source, e := OpenPool(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer source.Close()
	target, e := OpenPool(ctx, targetDSN)
	if e != nil {
		t.Fatal(e)
	}
	defer target.Close()
	for _, name := range []string{source.Config().ConnConfig.Database, target.Config().ConnConfig.Database} {
		if !strings.HasPrefix(name, "campusos_dbbackup_test_") {
			t.Fatal("refuse non-owned database")
		}
	}
	if source.Config().ConnConfig.Database == target.Config().ConnConfig.Database {
		t.Fatal("distinct source and empty target required")
	}
	if _, e = source.Exec(ctx, `INSERT INTO users(id,username,nickname,email) VALUES(9804001,'backup-fixture','Backup fixture','backup-fixture@example.test')`); e != nil {
		t.Fatal(e)
	}
	users := repo.NewPgUserRepository(source)
	sessions, e := identityservice.NewSessionService(repo.NewPgSessionRepository(source), users, auth.NewJWTManager(auth.JWTConfig{Secret: "owned-backup-test-secret", AccessTTL: time.Hour}), identityservice.SessionConfig{IPHashSecret: "owned-fixture-ip-hash"})
	if e != nil {
		t.Fatal(e)
	}
	user, e := users.GetByID(ctx, "9804001")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = sessions.Issue(ctx, user, identityservice.SessionMetadata{}); e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	backup := dbbackup.NewPostgres(ctx, source, dsn, dir, snapshotAdmin{}, reliability.NewService(transaction.NewMemory(), reliability.NewMemoryStore()))
	defer backup.Close()
	resolve := func(context.Context) (identityport.PrincipalContext, error) {
		return identityport.PrincipalContext{Contract: identityport.PrincipalContract, Actor: identityport.PrincipalRef{Kind: "admin", ID: "22001"}, Audience: "admin", AuthenticationStrength: "password", CredentialID: "33001", AdminMFAOptional: true}, nil
	}
	before, e := backup.Read(ctx, resolve)
	if e != nil || !before.Available {
		t.Fatal("real dump service unavailable", e)
	}
	if _, e = backup.Run(ctx, resolve, dbbackup.RunRequest{Revision: before.Policy.Revision, RequestKey: strings.Repeat("a", 32)}); e != nil {
		t.Fatal(e)
	}
	for {
		state, e := backup.Read(ctx, resolve)
		if e != nil {
			t.Fatal(e)
		}
		if !state.Status.Running {
			if state.Latest == nil || state.Status.Error != "" {
				t.Fatal("real pg_dump failed", state.Status.Error)
			}
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("backup timed out")
		case <-time.After(50 * time.Millisecond):
		}
	}
	archive := filepath.Join(dir, "database-backup.tar")
	if _, e = dbbackup.Verify(archive); e != nil {
		t.Fatal("archive verify", e)
	}
	migrations := filepath.Join("..", "..", "..", "migrations")
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "owned-files-preserved"), []byte("retained"), 0600)
	state, e := ApplyDatabaseSnapshot(ctx, target, targetDSN, archive, ApplyOptions{DataRoot: root, Database: target.Config().ConnConfig.Database, Migrations: migrations})
	if e != nil {
		t.Fatal("empty-target restore", e)
	}
	if state.Phase != "quarantined" || !state.EgressPaused {
		t.Fatal("restore released authority")
	}
	var count, revoked int
	var version int64
	if e = target.QueryRow(ctx, `SELECT count(*),max(auth_version) FROM users WHERE id=9804001`).Scan(&count, &version); e != nil || count != 1 || version <= user.AuthVersion {
		t.Fatal("User data missing or authority not rotated", e)
	}
	if e = target.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE user_id=9804001 AND revoked_at IS NOT NULL`).Scan(&revoked); e != nil || revoked != 1 {
		t.Fatal("restored session not revoked", e)
	}
	if _, _, e = Startup(ctx, target, root); !errors.Is(e, ErrQuarantined) {
		t.Fatal("unreviewed database started", e)
	}
	if _, e = ApplyDatabaseSnapshot(ctx, target, targetDSN, archive, ApplyOptions{DataRoot: root, Database: target.Config().ConnConfig.Database, Migrations: migrations}); e == nil {
		t.Fatal("nonempty target overwritten")
	}
	if b, e := os.ReadFile(filepath.Join(root, "owned-files-preserved")); e != nil || string(b) != "retained" {
		t.Fatal("database-only restore altered files")
	}
}
