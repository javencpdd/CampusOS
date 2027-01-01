package db

import (
	"context"
	"errors"
	"maps"

	"github.com/jackc/pgx/v5"
)

// Maintenance exposes a narrow mutation port to the owners participating
// in a single offline transaction. It cannot commit or connect elsewhere.
type Maintenance struct {
	tx     pgx.Tx
	counts map[string]int64
}

// RequireExclusive also protects callers that bypass the CLI and supply an
// ordinary pool. The two-key advisory lock is local to the current database.
func RequireExclusive(ctx context.Context, tx pgx.Tx) error {
	var held bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM pg_catalog.pg_locks WHERE locktype='advisory'
 AND pid=pg_backend_pid() AND classid=178260 AND objid=310 AND objsubid=2
 AND mode='ExclusiveLock' AND granted)`).Scan(&held)
	if err != nil {
		return err
	}
	if !held {
		return ErrBusy
	}
	return nil
}

func NewMaintenance(ctx context.Context, tx pgx.Tx) (*Maintenance, error) {
	if err := RequireExclusive(ctx, tx); err != nil {
		return nil, err
	}
	return &Maintenance{tx: tx, counts: make(map[string]int64)}, nil
}

type Change struct {
	Name string
	SQL  string
	Args []any
}

func (m *Maintenance) Apply(ctx context.Context, changes ...Change) error {
	for _, c := range changes {
		if _, used := m.counts[c.Name]; used || c.Name == "" {
			return errors.New("missing or repeated maintenance operation")
		}
		tag, err := m.tx.Exec(ctx, c.SQL, c.Args...)
		if err != nil {
			return err
		}
		m.counts[c.Name] = tag.RowsAffected()
	}
	return nil
}

func (m *Maintenance) Counts() map[string]int64 { return maps.Clone(m.counts) }
