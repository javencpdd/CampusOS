package postgres

import (
	"context"

	api "github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

// Read just the live pointer. Acquire locks in the same collection-first
// order used by publication changes. No content is loaded for a webhook.
func (s *Store) Publication(ctx context.Context, in api.Reference) (api.Reference, error) {
	q := s.db.SQL(ctx)
	var ref api.Reference
	err := q.QueryRow(ctx, `SELECT id,revision FROM knowledge.collections
 WHERE id=(SELECT collection_id FROM knowledge.materials WHERE id=$1)
 AND enabled AND audience='public' FOR SHARE`, in.ID).Scan(&ref.ID, &ref.Revision)
	if err != nil {
		return api.Reference{}, translate(err)
	}
	var live bool
	err = q.QueryRow(ctx, `SELECT true FROM knowledge.materials WHERE id=$1 AND collection_id=$2 AND published_revision=$3 FOR SHARE`, in.ID, ref.ID, in.Revision).Scan(&live)
	if err != nil {
		return api.Reference{}, translate(err)
	}
	return ref, nil
}
