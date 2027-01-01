package postgres

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
)

func (s *Store) BindingCount(ctx context.Context) (int64, error) {
	var total int64
	err := s.db.SQL(ctx).QueryRow(ctx, "SELECT count(*) FROM assets.bindings").Scan(&total)
	return total, err
}

func (s *Store) Holds(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]domain.Hold, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT b.id,b.source,o.id,o.owner_id,o.name,o.media_type,o.size_bytes,o.state IN ('ready','trash')
 FROM assets.bindings b JOIN assets.objects o ON o.id=b.object_id WHERE b.id=ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[uuid.UUID]domain.Hold, len(ids))
	for rows.Next() {
		var h domain.Hold
		if err = rows.Scan(&h.ID, &h.Source, &h.ObjectID, &h.OwnerID, &h.Name, &h.MediaType, &h.Size, &h.Readable); err != nil {
			return nil, err
		}
		result[h.ID] = h
	}
	return result, rows.Err()
}
