package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type Store struct{ db *db.Database }

func New(d *db.Database) *Store { return &Store{d} }

func (s *Store) Volume(ctx context.Context) (uuid.UUID, bool, error) {
	var id uuid.UUID
	var fresh bool
	err := s.db.SQL(ctx).QueryRow(ctx, "SELECT id, NOT EXISTS(SELECT 1 FROM assets.objects) FROM assets.volume WHERE singleton").Scan(&id, &fresh)
	return id, fresh, err
}

func (s *Store) Usage(ctx context.Context, owner uuid.UUID, capacity int64) (api.Usage, error) {
	var out api.Usage
	err := s.db.SQL(ctx).QueryRow(ctx, "SELECT capacity,reserved,used FROM assets.quotas WHERE owner_id=$1", owner).Scan(&out.Capacity, &out.Reserved, &out.Used)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Usage{Capacity: capacity}, nil
	}
	return out, err
}

// Conditional arithmetic and the CHECK constraint serialize reservations
// from different browser sessions against one quota row.
func (s *Store) Adjust(ctx context.Context, owner uuid.UUID, reserved, used int64) error {
	res, err := s.db.SQL(ctx).Exec(ctx, `UPDATE assets.quotas SET reserved=reserved+$2,used=used+$3
 WHERE owner_id=$1 AND reserved+used+$2+$3<=capacity`, owner, reserved, used)
	if err == nil && res.RowsAffected() == 0 {
		return api.ErrQuota
	}
	return err
}

func (s *Store) Reserve(ctx context.Context, owner uuid.UUID, in api.Reserve, kind string, capacity int64) (api.Version, error) {
	tx := s.db.SQL(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO assets.quotas(owner_id,capacity) VALUES($1,$2) ON CONFLICT DO NOTHING`, owner, capacity); err != nil {
		return api.Version{}, err
	}
	if err := s.Adjust(ctx, owner, in.Size, 0); err != nil {
		return api.Version{}, err
	}
	var ref api.Version
	err := tx.QueryRow(ctx, `INSERT INTO assets.objects(owner_id,name,size_bytes,media_type,expected_sha256,state,deadline)
 VALUES($1,$2,$3,$4,$5,'reserved',clock_timestamp()+interval '15 minutes') RETURNING id,revision`, owner, in.Name, in.Size, kind, in.SHA256).Scan(&ref.ID, &ref.Revision)
	return ref, err
}

func (s *Store) List(ctx context.Context, owner uuid.UUID, view string, p paging.Position) ([]api.Entry, error) {
	sql := `SELECT o.id,o.revision,o.name,o.media_type,o.size_bytes,o.created_at,
 (SELECT count(*) FROM assets.bindings b WHERE b.object_id=o.id)
 FROM assets.objects o WHERE o.owner_id=$1 AND o.state=$2`
	args := []any{owner, view, paging.Size + 1}
	if p.ID != uuid.Nil {
		sql += " AND (o.created_at,o.id)<($4,$5)"
		args = append(args, p.Time, p.ID)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, sql+" ORDER BY o.created_at DESC,o.id DESC LIMIT $3", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.Entry{}
	for rows.Next() {
		var o api.Entry
		if err = rows.Scan(&o.ID, &o.Revision, &o.Name, &o.MediaType, &o.Size, &o.CreatedAt, &o.References); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

const columns = `o.id,o.owner_id,o.name,o.size_bytes,o.media_type,o.revision,o.state,o.expected_sha256,o.sha256,
 COALESCE(o.deadline<=clock_timestamp(),false)`

func scan(row pgx.Row) (domain.Object, error) {
	var o domain.Object
	err := row.Scan(&o.ID, &o.Owner, &o.Name, &o.Size, &o.MediaType, &o.Revision, &o.State, &o.Expected, &o.Digest, &o.Expired)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Object{}, api.ErrNotFound
	}
	return o, err
}

func (s *Store) Owned(ctx context.Context, owner, id uuid.UUID, lock bool) (domain.Object, error) {
	sql := "SELECT " + columns + " FROM assets.objects o WHERE o.id=$1 AND o.owner_id=$2"
	if lock {
		sql += " FOR UPDATE OF o"
	}
	return scan(s.db.SQL(ctx).QueryRow(ctx, sql, id, owner))
}

func (s *Store) Move(ctx context.Context, o domain.Object, state, digest string) (api.Version, error) {
	var ref api.Version
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE assets.objects SET state=$4,sha256=$5,
 revision=revision+CASE WHEN $4='writing' THEN 0 ELSE 1 END,updated_at=clock_timestamp(),
 deadline=CASE $4 WHEN 'writing' THEN clock_timestamp()+interval '5 minutes'
 WHEN 'trash' THEN clock_timestamp()+interval '7 days'
 WHEN 'purging' THEN clock_timestamp() WHEN 'cancelled' THEN clock_timestamp() END
 WHERE id=$1 AND revision=$2 AND state=$3 RETURNING id,revision`, o.ID, o.Revision, o.State, state, digest).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Version{}, api.ErrConflict
	}
	return ref, err
}
