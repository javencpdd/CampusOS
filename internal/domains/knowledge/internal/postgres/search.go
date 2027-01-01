package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

// Scopes are computed by the application from authoritative directories.
// Neither result text nor source metadata is returned to the reader here.
func (s *Store) Candidates(ctx context.Context, terms []int64, collections, boards []uuid.UUID, after paging.Position) ([]domain.Candidate, error) {
	sql := `SELECT id,kind,source_id,revision,scope_revision,source_time FROM knowledge.search_items
 WHERE terms @> $1::bigint[]`
	args := []any{terms, collections, boards, domain.BatchSize}
	// A scalar equality preserves the ordered scan for an approved collection
	// or a single board. The general case still checks each kind separately.
	if len(collections)+len(boards) == 1 {
		sql += ` AND scope_id=$2 AND kind=$3`
		if len(collections) == 1 {
			args[1], args[2] = collections[0], domain.Materials
		} else {
			args[1], args[2] = boards[0], domain.Threads
		}
	} else {
		sql += ` AND ((kind='material' AND scope_id=ANY($2::uuid[]))
 OR (kind='thread' AND scope_id=ANY($3::uuid[])))`
	}
	if after.ID != uuid.Nil {
		sql += ` AND (source_time,id)<($5,$6)`
		args = append(args, after.Time, after.ID)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, sql+` ORDER BY source_time DESC,id DESC LIMIT $4`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Candidate, error) {
		var c domain.Candidate
		r := &c.Citation
		err := row.Scan(&c.Key, &r.Kind, &r.ID, &r.Revision, &r.ScopeRevision, &c.Time)
		return c, err
	})
}
