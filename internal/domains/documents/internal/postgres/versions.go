package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/documents/api"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s *Store) Insert(ctx context.Context, id uuid.UUID, v domain.Version) error {
	result, err := s.db.SQL(ctx).Exec(ctx, `INSERT INTO documents.versions
 (document_id,number,binding_id,object_id,name,media_type,size_bytes)
 VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (document_id,object_id) DO NOTHING`,
		id, v.Number, v.BindingID, v.ObjectID, v.Name, v.MediaType, v.Size)
	if err == nil && result.RowsAffected() != 1 {
		return api.ErrDuplicate
	}
	return err
}

const selectVersion = `SELECT number,binding_id,object_id,name,media_type,size_bytes,created_at
 FROM documents.versions WHERE document_id=$1`

func scan(row pgx.Row) (domain.Version, error) {
	var v domain.Version
	err := row.Scan(&v.Number, &v.BindingID, &v.ObjectID, &v.Name, &v.MediaType, &v.Size, &v.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Version{}, api.ErrHidden
	}
	v.CreatedAt = v.CreatedAt.UTC()
	return v, err
}
func (s *Store) File(ctx context.Context, id uuid.UUID, n int64) (domain.Version, error) {
	return scan(s.db.SQL(ctx).QueryRow(ctx, selectVersion+" AND number=$2", id, n))
}
func (s *Store) Versions(ctx context.Context, id uuid.UUID, before int64) ([]domain.Version, error) {
	query := selectVersion
	args := []any{id, paging.Size + 1}
	if before > 0 {
		query += " AND number<$3"
		args = append(args, before)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, query+" ORDER BY number DESC LIMIT $2", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.Version, 0, paging.Size+1)
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Store) Remove(ctx context.Context, id uuid.UUID, n int64) error {
	r, err := s.db.SQL(ctx).Exec(ctx, "DELETE FROM documents.versions WHERE document_id=$1 AND number=$2", id, n)
	if err == nil && r.RowsAffected() != 1 {
		return api.ErrHidden
	}
	return err
}
