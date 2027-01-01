package snapshot

import (
	"context"
	"io"
	"os"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/version"
)

// Explicit text settings keep COPY representation stable between sessions.
// Logical order follows each table's real primary key, including composite keys.
func configure(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SET LOCAL search_path=pg_catalog;
 SET LOCAL timezone='UTC'; SET LOCAL DateStyle='ISO, YMD';
 SET LOCAL intervalstyle='postgres'; SET LOCAL extra_float_digits=3;
 SET LOCAL bytea_output='hex'; SET LOCAL client_encoding='UTF8'`)
	return err
}

func metadata(ctx context.Context, tx pgx.Tx, s bootstrap.Status) (Manifest, error) {
	if err := configure(ctx, tx); err != nil {
		return Manifest{}, err
	}
	n, fp, err := Fingerprint()
	if err != nil || n != s.Version {
		return Manifest{}, ErrVersion
	}
	m := Manifest{Format: Format, Instance: s.Instance.ID, Epoch: s.Instance.Epoch, Application: version.Display,
		Revision: version.Revision, Schema: n, Migrations: fp}
	err = tx.QueryRow(ctx, `SELECT transaction_timestamp(),current_setting('server_version_num')::int/10000,
 current_setting('server_encoding'),datcollate,datctype,(SELECT structure FROM operations.schema_history WHERE version=$1)
 FROM pg_database WHERE datname=current_database()`, n).Scan(&m.Created, &m.PostgreSQL, &m.Encoding, &m.Collation, &m.CType, &m.Structure)
	m.Created = m.Created.UTC()
	return m, err
}

func compareEnvironment(m, source Manifest) error {
	if m.Structure != source.Structure || m.PostgreSQL != source.PostgreSQL || m.Encoding != source.Encoding ||
		m.Collation != source.Collation || m.CType != source.CType {
		return ErrVersion
	}
	return nil
}

func writeTables(ctx context.Context, tx pgx.Tx, target *os.Root) ([]Table, error) {
	tables, err := catalog(ctx, tx)
	if err != nil {
		return nil, err
	}
	var dest *os.Root
	if target != nil {
		dest, err = subdir(target, "database", true)
		if err != nil {
			return nil, err
		}
		defer dest.Close()
	}
	out := make([]Table, len(tables))
	for i, r := range tables {
		t := &out[i]
		t.Name = r.name
		sql := "COPY (SELECT " + fields(r.columns) + " FROM " + r.id() + " ORDER BY " + fields(r.key) + ") TO STDOUT WITH (FORMAT text, ENCODING 'UTF8')"
		t.Bytes, t.SHA256, err = capture(ctx, dest, r.name+".copy", func(w io.Writer) error {
			tag, err := tx.Conn().PgConn().CopyTo(ctx, w, sql)
			t.Rows = tag.RowsAffected()
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	if dest != nil {
		err = Sync(dest)
	}
	return out, err
}

// Export writes only data and sequence positions. The freshly installed
// target keeps its own verified history. An empty destination is never reused.
func Export(ctx context.Context, tx pgx.Tx, cfg config.Config, s bootstrap.Status, target *os.Root) (Manifest, error) {
	if err := s.Instance.Active(); err != nil {
		return Manifest{}, err
	}
	m, err := metadata(ctx, tx, s)
	if err != nil {
		return Manifest{}, err
	}
	m.ID = uuid.New()
	if m.Keys, err = references(cfg); err != nil {
		return Manifest{}, err
	}
	if m.Tables, err = writeTables(ctx, tx, target); err != nil {
		return Manifest{}, err
	}
	if m.Sequences, err = sequences(ctx, tx); err != nil {
		return Manifest{}, err
	}
	return m, m.Validate()
}

// Match compares every table including command receipts and the instance
// epoch. A count alone would silently accept in-place withdrawals or edits.
func Match(ctx context.Context, tx pgx.Tx, s bootstrap.Status, m Manifest) error {
	current, err := metadata(ctx, tx, s)
	if err != nil {
		return err
	}
	if err = compareEnvironment(current, m); err != nil {
		return err
	}
	if current.Instance != m.Instance || current.Epoch != m.Epoch {
		return ErrDifferent
	}
	rows, err := writeTables(ctx, tx, nil)
	if err != nil {
		return err
	}
	seqs, err := sequences(ctx, tx)
	if err != nil {
		return err
	}
	if !slices.Equal(rows, m.Tables) || !slices.Equal(seqs, m.Sequences) {
		return ErrDifferent
	}
	return nil
}
