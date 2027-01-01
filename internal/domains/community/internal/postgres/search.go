package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

func (s *Store) IndexThreadIDs(ctx context.Context, board, after uuid.UUID, limit int) ([]uuid.UUID, error) {
	sql := `SELECT id FROM community.threads WHERE id>$1`
	args := []any{after, limit}
	if board != uuid.Nil {
		sql += ` AND board_id=$3`
		args = append(args, board)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, sql+` ORDER BY id LIMIT $2`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

func (s *Store) CampusTexts(ctx context.Context, ids []uuid.UUID) ([]api.CampusText, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT t.id,t.revision,b.id,b.revision,b.name,t.title,t.body,t.updated_at
 FROM community.threads t JOIN community.boards b ON b.id=t.board_id
 WHERE t.id=ANY($1::uuid[]) AND b.enabled AND t.status='published' AND t.visibility='members'
 ORDER BY t.id FOR SHARE OF b,t`, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.CampusText, error) {
		var t api.CampusText
		err := row.Scan(&t.ID, &t.Revision, &t.BoardID, &t.BoardRevision, &t.BoardName, &t.Title, &t.Body, &t.Time)
		t.Time = t.Time.UTC()
		return t, err
	})
}
