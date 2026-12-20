package recovery

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/campusos/CampusOS/internal/operations/dbbackup"
	"github.com/campusos/CampusOS/pkg/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ApplyDatabaseSnapshot restores only into an empty database, preserving disk
// files. It uses the same durable startup barrier and authority quarantine as
// full-site recovery. An ordinary running database can never be overwritten.
func ApplyDatabaseSnapshot(ctx context.Context, pool *pgxpool.Pool, dsn, archive string, options ApplyOptions) (*State, error) {
	root, e := filepath.Abs(options.DataRoot)
	if e != nil || root == "/" || options.DataRoot == "" || options.Database == "" || options.Migrations == "" {
		return nil, ErrQuarantined
	}
	dump, e := dbbackup.OpenVerifiedDump(archive)
	if e != nil {
		return nil, e
	}
	defer dump.Close()
	digest, e := dbbackup.RuntimeSchemaDigest(options.Migrations)
	if e != nil || digest != dump.Manifest.SchemaSHA256 {
		return nil, errors.New("recovery.archive_schema_mismatch")
	}
	var actualDB string
	var version int
	if e = pool.QueryRow(ctx, `SELECT current_database(),current_setting('server_version_num')::integer`).Scan(&actualDB, &version); e != nil || actualDB != options.Database || version/10000 != dump.Manifest.PostgreSQLMajor {
		return nil, errors.New("recovery.database_mismatch")
	}
	if e = dbbackup.CheckClientMajor(ctx, "pg_restore", dump.Manifest.PostgreSQLMajor); e != nil {
		return nil, e
	}
	c, unlock, e := exclusive(ctx, pool)
	if e != nil {
		return nil, e
	}
	defer unlock()
	var objects, others int
	e = c.QueryRow(ctx, `SELECT (SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname!~'^pg_' AND n.nspname<>'information_schema')+(SELECT count(*) FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname!~'^pg_' AND n.nspname<>'information_schema'),(SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid() AND application_name<>'campusos-recovery')`).Scan(&objects, &others)
	if e != nil || objects != 0 {
		return nil, errors.New("recovery.empty_database_required")
	}
	if others != 0 {
		return nil, errors.New("recovery.database_clients_active")
	}
	marker, e := ReadMarker(root)
	if e != nil || marker != nil && marker.Phase == "quarantined" && marker.ArchiveSHA != dump.ArchiveSHA {
		return nil, ErrQuarantined
	}
	connection, e := database.ParseConnection(dsn)
	if e != nil || connection.CheckPool(pool) != nil {
		return nil, errors.New("recovery.database_mismatch")
	}
	restorer, e := dbbackup.PreparePostgreSQLRestore(connection)
	if e != nil {
		return nil, e
	}
	epoch, e := NewEpoch()
	if e != nil {
		return nil, e
	}
	s := &State{Epoch: epoch, ArchiveSHA: dump.ArchiveSHA, Phase: "quarantined", EgressPaused: true}
	if e = WriteMarker(root, *s); e != nil {
		return nil, e
	}
	if e = restorer.Restore(ctx, dump); e != nil {
		return nil, e
	}
	if e = CheckMigrations(ctx, pool, options.Migrations); e != nil {
		return nil, e
	}
	if e = Quarantine(ctx, c, *s); e != nil {
		return nil, e
	}
	return s, nil
}
