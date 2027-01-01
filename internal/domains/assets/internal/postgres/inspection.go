package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
)

func (s *Store) Overview(ctx context.Context) (api.Overview, error) {
	v := api.Overview{Recent: []api.Inspection{}}
	q := s.db.SQL(ctx)
	err := q.QueryRow(ctx, `SELECT count(*),COALESCE(sum(reserved),0)::bigint,COALESCE(sum(used),0)::bigint,
 (SELECT count(*) FROM assets.objects WHERE state='ready'),
 (SELECT count(*) FROM assets.objects WHERE state='trash'),
 (SELECT count(*) FROM assets.objects WHERE state IN ('writing','reserved','purging','cancelled')),
 (SELECT count(*) FROM assets.bindings) FROM assets.quotas`).Scan(&v.Owners, &v.Reserved, &v.Used, &v.Ready, &v.Trashed, &v.Pending, &v.Bindings)
	if err != nil {
		return v, err
	}
	v.Recent, err = s.inspections(ctx, 5)
	return v, err
}

func (s *Store) inspections(ctx context.Context, limit int) ([]api.Inspection, error) {
	recent := []api.Inspection{}
	q := s.db.SQL(ctx)
	rows, err := q.Query(ctx, `SELECT checked_at,examined,missing,corrupt,untracked,quota_drift,pending,broken_bindings
 FROM assets.inspections ORDER BY checked_at DESC,id DESC LIMIT $1`, limit)
	if err != nil {
		return recent, err
	}
	defer rows.Close()
	for rows.Next() {
		var r api.Inspection
		if err = rows.Scan(&r.CheckedAt, &r.Examined, &r.Missing, &r.Corrupt, &r.Untracked, &r.QuotaDrift, &r.Pending, &r.BrokenBindings); err != nil {
			return recent, err
		}
		recent = append(recent, r)
	}
	return recent, rows.Err()
}

func (s *Store) Differences(ctx context.Context) (api.Inspection, error) {
	var v api.Inspection
	err := s.db.SQL(ctx).QueryRow(ctx, `WITH facts AS (
 SELECT owner_id,sum(size_bytes) FILTER(WHERE state IN ('writing','reserved')) AS reserved,
 sum(size_bytes) FILTER(WHERE state IN ('ready','trash','purging')) AS used
 FROM assets.objects GROUP BY owner_id
 )
 SELECT count(*),
 (SELECT count(*) FROM assets.objects WHERE state IN ('reserved','writing','cancelled','purging'))
 FROM assets.quotas q LEFT JOIN facts f USING(owner_id)
 WHERE q.reserved<>COALESCE(f.reserved,0) OR q.used<>COALESCE(f.used,0)`).Scan(&v.QuotaDrift, &v.Pending)
	return v, err
}

func (s *Store) Originals(ctx context.Context, after uuid.UUID) ([]domain.Object, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, "SELECT "+columns+` FROM assets.objects o WHERE state IN ('ready','trash') AND id>$1 ORDER BY id LIMIT 128`, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var objects []domain.Object
	for rows.Next() {
		o, err := scan(rows)
		if err != nil {
			return nil, err
		}
		objects = append(objects, o)
	}
	return objects, rows.Err()
}

func (s *Store) States(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, "SELECT id,state FROM assets.objects WHERE id=ANY($1::uuid[])", ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	states := map[uuid.UUID]string{}
	for rows.Next() {
		var id uuid.UUID
		var state string
		if err := rows.Scan(&id, &state); err != nil {
			return nil, err
		}
		states[id] = state
	}
	return states, rows.Err()
}

func (s *Store) Save(ctx context.Context, v *api.Inspection) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO assets.inspections(examined,missing,corrupt,untracked,quota_drift,pending,broken_bindings)
 VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id,checked_at`, v.Examined, v.Missing, v.Corrupt, v.Untracked, v.QuotaDrift, v.Pending, v.BrokenBindings).Scan(&id, &v.CheckedAt)
	return id, err
}
