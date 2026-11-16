package dbbackup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Dumper interface {
	Dump(context.Context, *os.File) (Manifest, error)
}

type PostgreSQLDumper struct {
	pool                *pgxpool.Pool
	dsn, user, password string
	major               int
}

// The database is deployment-selected. Credentials never enter command args,
// output, audit, backup metadata, or the child process's general environment.
func NewPostgreSQLDumper(ctx context.Context, pool *pgxpool.Pool, dsn string) (*PostgreSQLDumper, error) {
	if pool == nil {
		return nil, ErrUnavailable
	}
	for _, name := range []string{"pg_dump", "pg_restore"} {
		if _, e := exec.LookPath(name); e != nil {
			return nil, ErrUnavailable
		}
	}
	u, e := url.Parse(dsn)
	if e != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
		return nil, ErrUnavailable
	}
	cfg, e := pgx.ParseConfig(dsn)
	if e != nil {
		return nil, ErrUnavailable
	}
	if u.User != nil {
		u.User = url.User(u.User.Username())
	}
	q := u.Query()
	q.Del("password")
	if q.Get("sslpassword") != "" {
		return nil, ErrUnavailable
	}
	u.RawQuery = q.Encode()
	var version int
	if e = pool.QueryRow(ctx, "SELECT current_setting('server_version_num')::integer").Scan(&version); e != nil {
		return nil, ErrUnavailable
	}
	major := version / 10000
	for _, tool := range []string{"pg_dump", "pg_restore"} {
		if e := CheckClientMajor(ctx, tool, major); e != nil {
			return nil, ErrUnavailable
		}
	}
	return &PostgreSQLDumper{pool: pool, dsn: u.String(), user: cfg.User, password: cfg.Password, major: major}, nil
}
func CheckClientMajor(ctx context.Context, tool string, major int) error {
	if tool != "pg_dump" && tool != "pg_restore" {
		return ErrInvalid
	}
	b, e := exec.CommandContext(ctx, tool, "--version").Output()
	if e != nil {
		return ErrUnavailable
	}
	parts := strings.Fields(string(b))
	if len(parts) < 3 {
		return ErrUnavailable
	}
	v, e := strconv.Atoi(strings.Split(parts[2], ".")[0])
	if e != nil || v != major {
		return ErrUnavailable
	}
	return nil
}
func (d *PostgreSQLDumper) schema(ctx context.Context) (string, error) {
	var text string
	e := d.pool.QueryRow(ctx, `SELECT COALESCE(string_agg(version || ':' || checksum, E'\n' ORDER BY version),'') FROM schema_migrations`).Scan(&text)
	if e != nil || text == "" {
		return "", ErrUnavailable
	}
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:]), nil
}

type limitedFile struct {
	file *os.File
	size int64
}

func (w *limitedFile) Write(b []byte) (int, error) {
	if w.size+int64(len(b)) > MaxDumpBytes {
		return 0, ErrUnavailable
	}
	n, e := w.file.Write(b)
	w.size += int64(n)
	return n, e
}
func (d *PostgreSQLDumper) Dump(ctx context.Context, out *os.File) (Manifest, error) {
	m := Manifest{Contract: "campusos.database-backup/v1", Scope: "database-only", PostgreSQLMajor: d.major}
	before, e := d.schema(ctx)
	if e != nil {
		return m, e
	}
	cmd := exec.CommandContext(ctx, "pg_dump", "--format=custom", "--no-owner", "--no-privileges", "--lock-wait-timeout=30s", "--dbname", d.dsn)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "LANG=C.UTF-8", "PGUSER=" + d.user, "PGPASSWORD=" + d.password}
	w := &limitedFile{file: out}
	cmd.Stdout = w
	cmd.Stderr = io.Discard
	if cmd.Run() != nil || w.size < 1 {
		return m, ErrUnavailable
	}
	if e = out.Sync(); e != nil {
		return m, e
	}
	if _, e = out.Seek(0, io.SeekStart); e != nil {
		return m, e
	}
	// Read the already-open descriptor; never reopen a temporary pathname.
	check := exec.CommandContext(ctx, "pg_restore", "--list")
	check.Stdin = out
	check.Stdout = io.Discard
	check.Stderr = io.Discard
	if check.Run() != nil {
		return m, ErrInvalid
	}
	after, e := d.schema(ctx)
	if e != nil || before != after {
		return m, ErrConflict
	}
	if _, e = out.Seek(0, io.SeekStart); e != nil {
		return m, e
	}
	hash := sha256.New()
	n, e := io.Copy(hash, out)
	if e != nil || n != w.size {
		return m, ErrInvalid
	}
	m.DumpBytes = n
	m.DumpSHA256 = hex.EncodeToString(hash.Sum(nil))
	m.SchemaSHA256 = before
	return m, nil
}

// A session lock serializes policy changes and jobs across API processes.
// It is released on connection death as well as normal shutdown.
type leaseGuard struct {
	release func()
	check   func(context.Context) error
}

func postgresLease(pool *pgxpool.Pool) func(context.Context) (*leaseGuard, error) {
	return func(ctx context.Context) (*leaseGuard, error) {
		c, e := pool.Acquire(ctx)
		if e != nil {
			return nil, ErrUnavailable
		}
		var ok bool
		if e = c.QueryRow(ctx, "SELECT pg_try_advisory_lock(1128354383, 1145193010)").Scan(&ok); e != nil || !ok {
			c.Release()
			return nil, ErrConflict
		}
		pid := c.Conn().PgConn().PID()
		guard := &leaseGuard{check: func(ctx context.Context) error {
			var current bool
			if e := c.QueryRow(ctx, "SELECT pg_backend_pid()=$1", pid).Scan(&current); e != nil || !current {
				return ErrUnavailable
			}
			return nil
		}}
		guard.release = func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5e9)
			defer cancel()
			var released bool
			if e := c.QueryRow(ctx, "SELECT pg_advisory_unlock(1128354383, 1145193010)").Scan(&released); e != nil || !released {
				_ = c.Conn().Close(ctx)
			}
			c.Release()
		}
		return guard, nil
	}
}
func postgresEpoch(pool *pgxpool.Pool) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		var epoch string
		e := pool.QueryRow(ctx, `SELECT COALESCE((SELECT epoch FROM instance_recovery_epochs WHERE singleton),'original')`).Scan(&epoch)
		return epoch, e
	}
}
