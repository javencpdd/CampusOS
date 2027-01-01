package postgres

import (
	"context"

	api "github.com/campusos/CampusOS/internal/domains/assets/api"
)

func (s *Store) Operations(ctx context.Context) (api.Operations, error) {
	var out api.Operations
	out.Latest = []api.Inspection{}
	q := s.db.SQL(ctx)
	err := q.QueryRow(ctx, `SELECT count(*) FROM assets.objects WHERE deadline IS NOT NULL
 AND state IN ('writing','reserved','purging','cancelled')`).Scan(&out.Pending)
	if err != nil {
		return out, err
	}
	out.Latest, err = s.inspections(ctx, 1)
	return out, err
}
