package postgres

import (
	"context"

	"github.com/google/uuid"
)

func (s *Store) ArticleOwners(ctx context.Context, threads []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT id,author_id FROM community.threads WHERE kind='article' AND id=ANY($1::uuid[])`, threads)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	owners := make(map[uuid.UUID]uuid.UUID, len(threads))
	for rows.Next() {
		var id, owner uuid.UUID
		if err := rows.Scan(&id, &owner); err != nil {
			return nil, err
		}
		owners[id] = owner
	}
	return owners, rows.Err()
}
