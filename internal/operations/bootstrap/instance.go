package bootstrap

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
)

const instanceMigration = 31

var (
	ErrQuarantined = errors.New("restored instance quarantined: verify the recovery before activation")
	ErrSealed      = errors.New("source instance sealed: use the approved successor")
	ErrChanged     = errors.New("instance epoch changed: verify the database before restarting")
)

type Instance struct {
	ID, Epoch             uuid.UUID
	State                 string
	Snapshot, Counterpart uuid.UUID
	Manifest              string
	ChangedAt             time.Time
}

func (i Instance) Active() error {
	if i.ID == uuid.Nil || i.Epoch == uuid.Nil {
		return ErrDrift
	}
	switch i.State {
	case "active":
		return nil
	case "sealed":
		return ErrSealed
	case "quarantined":
		return ErrQuarantined
	default:
		return ErrDrift
	}
}

type query interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func instance(ctx context.Context, q query) (Instance, error) {
	var i Instance
	err := q.QueryRow(ctx, `SELECT id,epoch,state,coalesce(snapshot_id,$1),coalesce(counterpart,$1),coalesce(manifest_digest,''),changed_at
 FROM operations.instance WHERE singleton`, uuid.Nil).Scan(&i.ID, &i.Epoch, &i.State, &i.Snapshot, &i.Counterpart, &i.Manifest, &i.ChangedAt)
	if err != nil {
		return Instance{}, ErrDrift
	}
	return i, nil
}

func OpenWriter(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	return db.OpenService(ctx, cfg, Admission())
}

// Admission pins a pool to the epoch seen on its first connection. When
// PostgreSQL restarts or a pool becomes idle, a stale service cannot
// reconnect to an isolated database or to its promoted replacement.
func Admission() func(context.Context, *pgx.Conn) error {
	var mu sync.Mutex
	var id, epoch uuid.UUID
	return func(ctx context.Context, c *pgx.Conn) error {
		var exists, initialized bool
		if err := c.QueryRow(ctx, `SELECT to_regclass('operations.instance') IS NOT NULL,to_regclass('operations.schema_history') IS NOT NULL`).Scan(&exists, &initialized); err != nil {
			return ErrDrift
		}
		if !initialized {
			return ErrUninitialized
		}
		if !exists {
			return ErrPending
		}
		row, err := instance(ctx, c)
		if err != nil {
			return err
		}
		if err = row.Active(); err != nil {
			return err
		}
		mu.Lock()
		defer mu.Unlock()
		if id != uuid.Nil && (id != row.ID || epoch != row.Epoch) {
			return ErrChanged
		}
		id, epoch = row.ID, row.Epoch
		return nil
	}
}
