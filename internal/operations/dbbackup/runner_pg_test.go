package dbbackup

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/campusos/CampusOS/internal/platform/reliability"
	"github.com/campusos/CampusOS/internal/platform/transaction"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Real PostgreSQL lease, dump and durable system audit; authorization is a
// named test port. No production policy or session is modified to advance time.
func TestScheduledBackupPostgresDumpLeaseAndSystemAudit(t *testing.T) {
	dsn := os.Getenv("CAMPUSOS_DATABASE_BACKUP_TEST_DSN")
	if dsn == "" {
		t.Skip("requires explicitly owned migrated PostgreSQL and matching clients")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	pool, e := pgxpool.New(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	if !strings.HasPrefix(pool.Config().ConnConfig.Database, "campusos_dbbackup_test_") {
		t.Fatal("refuse non-owned database")
	}
	s, resolve, _, _, _ := backupFixture(t)
	s.dumper, e = NewPostgreSQLDumper(ctx, pool, dsn)
	if e != nil {
		t.Fatal(e)
	}
	s.lease, s.epoch = postgresLease(pool), postgresEpoch(pool)
	s.reliable = reliability.NewService(transaction.NewPostgreSQL(pool), reliability.NewPostgreSQLStore(pool))
	now := time.Now()
	s.now = func() time.Time { return now }
	p := defaultPolicy()
	p.Mode = "interval"
	p.IntervalMinutes = 60
	if _, e = s.Update(ctx, resolve, p); e != nil {
		t.Fatal(e)
	}
	now = now.Add(61 * time.Minute)
	s.tick()
	s.wg.Wait()
	status, e := s.files.status()
	if e != nil || status.Running || status.Error != "" || status.Trigger != "scheduled" || s.files.Info("latest") == nil {
		t.Fatal("real scheduled job failed", e, status.Error)
	}
	var count int
	e = pool.QueryRow(ctx, `SELECT count(*) FROM platform_command_audits WHERE command_code='platform.database_backup.run.intent' AND actor_type='system' AND actor_id='database-backup-scheduler'`).Scan(&count)
	if e != nil || count < 1 {
		t.Fatal("durable scheduler audit missing", e)
	}
}
