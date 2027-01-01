package snapshot

import (
	"context"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/operations/bootstrap"
)

// Load installs a fresh database within the same exclusive transaction.
// Copy only into the tables installed from embedded migrations. Recompute
// their checksums afterwards, so a change between verification and COPY
// causes rollback. Deferred constraints handle the document revision cycle.
func Load(ctx context.Context, tx pgx.Tx, root *os.Root, m Manifest) error {
	if err := m.Validate(); err != nil {
		return err
	}
	s, err := bootstrap.InstallEmpty(ctx, tx)
	if err != nil {
		return err
	}
	if s.Applied != m.Schema || s.Version != m.Schema {
		return bootstrap.ErrNotEmpty
	}
	current, err := metadata(ctx, tx, s)
	if err != nil {
		return err
	}
	if err = compareEnvironment(current, m); err != nil {
		return err
	}
	tables, err := catalog(ctx, tx)
	if err != nil {
		return err
	}
	if len(tables) != len(m.Tables) {
		return ErrInvalid
	}
	ids := make([]string, len(tables))
	for i, t := range tables {
		if t.name != m.Tables[i].Name {
			return ErrInvalid
		}
		ids[i] = t.id()
	}
	source, err := subdir(root, "database", false)
	if err != nil {
		return err
	}
	defer source.Close()
	// Discard only the just-created seeds, including generated singleton
	// IDs and subscription rows. Never truncate an existing installation.
	if _, err = tx.Exec(ctx, "SET CONSTRAINTS ALL IMMEDIATE; TRUNCATE "+strings.Join(ids, ",")+" RESTART IDENTITY RESTRICT; SET CONSTRAINTS ALL DEFERRED"); err != nil {
		return err
	}
	for i, t := range tables {
		info := m.Tables[i]
		f, err := readFile(source, t.name+".copy", info.Bytes)
		if err != nil {
			return err
		}
		sql := "COPY " + t.id() + " (" + fields(t.columns) + ") FROM STDIN WITH (FORMAT text, ENCODING 'UTF8')"
		tag, err := tx.Conn().PgConn().CopyFrom(ctx, f, sql)
		f.Close()
		if err != nil {
			return err
		}
		if tag.RowsAffected() != info.Rows {
			return ErrInvalid
		}
	}
	if _, err = tx.Exec(ctx, "SET CONSTRAINTS ALL IMMEDIATE"); err != nil {
		return err
	}
	seqs, err := sequences(ctx, tx)
	if err != nil {
		return err
	}
	if len(seqs) != len(m.Sequences) {
		return ErrInvalid
	}
	for i, seq := range seqs {
		saved := m.Sequences[i]
		if saved.Name != seq.Name {
			return ErrInvalid
		}
		if _, err = tx.Exec(ctx, "SELECT setval($1::regclass,$2,$3)", seq.Name, saved.Value, saved.Called); err != nil {
			return err
		}
	}
	loaded, err := bootstrap.Survey(ctx, tx)
	if err != nil {
		return err
	}
	if err = loaded.Instance.Active(); err != nil {
		return err
	}
	return Match(ctx, tx, loaded, m)
}
