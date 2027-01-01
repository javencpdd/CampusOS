package postgres

import (
	"context"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
)

func (s *Store) AssetReferences(authors func(context.Context, []uuid.UUID) (map[uuid.UUID]uuid.UUID, error)) assets.ReferencePage {
	return func(ctx context.Context, after *uuid.UUID) ([]assets.Reference, error) {
		query := `SELECT id,object_id,thread_id,name,media_type,size_bytes FROM publishing.attachments`
		args := []any{assets.ReferenceLimit}
		if after != nil {
			query += " WHERE id>$2"
			args = append(args, *after)
		}
		rows, err := s.db.SQL(ctx).Query(ctx, query+" ORDER BY id LIMIT $1", args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var out []assets.Reference
		var threads []uuid.UUID
		for rows.Next() {
			var v assets.Reference
			var thread uuid.UUID
			if err := rows.Scan(&v.ID, &v.ObjectID, &thread, &v.Name, &v.MediaType, &v.Size); err != nil {
				return nil, err
			}
			out = append(out, v)
			threads = append(threads, thread)
		}
		if err = rows.Err(); err != nil || len(out) == 0 {
			return out, err
		}
		// Finish reading this cursor before consulting the community owner on
		// the same transaction. Withdrawn articles still retain their originals.
		rows.Close()
		ids, err := authors(ctx, threads)
		if err != nil {
			return nil, err
		}
		for i := range out {
			out[i].OwnerID = ids[threads[i]]
		}
		return out, nil
	}
}
