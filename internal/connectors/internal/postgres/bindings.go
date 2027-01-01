package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/connectors/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Store struct{ db *db.Database }

func New(d *db.Database) *Store { return &Store{db: d} }

const bindingFields = `id,revision,machine_id,machine_digest,protocol,collection_id,collection_revision,channel,allow_read,enabled,changed_at`

func readBinding(r pgx.Row) (api.Binding, error) {
	var b api.Binding
	err := r.Scan(&b.ID, &b.Revision, &b.MachineID, &b.MachineDigest, &b.Protocol, &b.Collection.ID, &b.Collection.Revision, &b.Channel, &b.AllowRead, &b.Enabled, &b.ChangedAt)
	return b, err
}

func (s *Store) Bindings(ctx context.Context) ([]api.Binding, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT `+bindingFields+` FROM connectors.bindings ORDER BY machine_id,protocol`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (api.Binding, error) { return readBinding(r) })
}

func (s *Store) Binding(ctx context.Context, m identity.Machine, protocol string) (api.Binding, error) {
	b, err := readBinding(s.db.SQL(ctx).QueryRow(ctx, `SELECT `+bindingFields+` FROM connectors.bindings
 WHERE machine_id=$1 AND protocol=$2 AND machine_digest=$3 AND enabled FOR SHARE`, m.ID, protocol, m.Digest))
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Binding{}, identity.ErrForbidden
	}
	return b, err
}

func change(row pgx.Row) (api.Reference, error) {
	var v api.Reference
	err := row.Scan(&v.ID, &v.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, api.ErrConflict
	}
	return v, err
}

func (s *Store) SetBinding(ctx context.Context, in api.SetBinding) (api.Reference, error) {
	args := []any{in.MachineID, in.Protocol, in.MachineDigest, in.Collection.ID, in.Collection.Revision, in.Channel, in.AllowRead}
	if in.ExpectedRevision == 0 {
		return change(s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO connectors.bindings
   (machine_id,protocol,machine_digest,collection_id,collection_revision,channel,allow_read)
   VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(machine_id,protocol) DO NOTHING RETURNING id,revision`, args...))
	}
	return change(s.db.SQL(ctx).QueryRow(ctx, `UPDATE connectors.bindings SET machine_digest=$3,collection_id=$4,
   collection_revision=$5,channel=$6,allow_read=$7,enabled=true,revision=revision+1,changed_at=clock_timestamp()
   WHERE machine_id=$1 AND protocol=$2 AND revision=$8 RETURNING id,revision`, append(args, in.ExpectedRevision)...))
}

func (s *Store) Disable(ctx context.Context, id uuid.UUID, rev int64) (api.Reference, error) {
	return change(s.db.SQL(ctx).QueryRow(ctx, `UPDATE connectors.bindings SET enabled=false,revision=revision+1,changed_at=clock_timestamp()
 WHERE id=$1 AND enabled AND revision=$2 RETURNING id,revision`, id, rev))
}
