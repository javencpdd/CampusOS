package postgres

import (
	"context"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
)

func (s *Store) AssetReferences(ctx context.Context, after *uuid.UUID) ([]assets.Reference, error) {
	query := `SELECT v.binding_id,v.object_id,d.owner_id,v.name,v.media_type,v.size_bytes FROM documents.versions v JOIN documents.items d ON d.id=v.document_id`
	args := []any{assets.ReferenceLimit}
	if after != nil {
		query += " WHERE v.binding_id>$2"
		args = append(args, *after)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, query+" ORDER BY v.binding_id LIMIT $1", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []assets.Reference

	for rows.Next() {
		var v assets.Reference

		if err := rows.Scan(&v.ID, &v.ObjectID, &v.OwnerID, &v.Name, &v.MediaType, &v.Size); err != nil {
			return nil, err
		}
		out = append(out, v)

	}
	return out, rows.Err()
}
