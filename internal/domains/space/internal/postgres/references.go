package postgres

import (
	"context"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
)

func (s *Store) AssetReferences(ctx context.Context, after *uuid.UUID) ([]assets.Reference, error) {
	query := `SELECT binding_id,object_id,owner_id FROM space.profiles WHERE binding_id IS NOT NULL`
	args := []any{assets.ReferenceLimit}
	if after != nil {
		query += " AND binding_id>$2"
		args = append(args, *after)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, query+" ORDER BY binding_id LIMIT $1", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []assets.Reference

	for rows.Next() {
		var v assets.Reference

		if err := rows.Scan(&v.ID, &v.ObjectID, &v.OwnerID); err != nil {
			return nil, err
		}
		out = append(out, v)

	}
	return out, rows.Err()
}
