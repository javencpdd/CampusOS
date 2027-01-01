package postgres

import (
	"context"

	"github.com/google/uuid"
)

// A caller changing a thread already holds the thread write lock. All
// complaint creators must take that same lock before opening a case.
func (s *Store) InReview(ctx context.Context, id uuid.UUID) (bool, error) {
	var blocked bool
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM moderation.cases
 WHERE target_kind='thread' AND target_id=$1 AND state IN ('pending','escalated','appealed'))`, id).Scan(&blocked)
	return blocked, err
}
