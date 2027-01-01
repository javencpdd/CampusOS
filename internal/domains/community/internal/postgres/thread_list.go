package postgres

import (
	"context"
	"strconv"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
)

func (s *Store) EnabledBoards(ctx context.Context) ([]api.Board, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, "SELECT id,name FROM community.boards WHERE enabled ORDER BY name,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.Board{}
	for rows.Next() {
		var board api.Board
		if err := rows.Scan(&board.ID, &board.Name); err != nil {
			return nil, err
		}
		out = append(out, board)
	}
	return out, rows.Err()
}

// Generate a small, fixed set of plans. All user values are parameters.
// Separate branches let the planner use the partial feed index on deep pages.
func listSQL(viewer uuid.UUID, s domain.Selection) (string, []any) {
	sql := `SELECT t.id,t.revision,t.kind,t.feed_label,t.archived,t.title,left(t.body,140),t.created_at,
 b.id,b.name,t.author_id,t.visibility,t.status,b.enabled,` + tagsSQL + `
 FROM community.threads t JOIN community.boards b ON b.id=t.board_id
 WHERE t.status='published' AND b.enabled`
	args := []any{}
	bind := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}
	if s.Mine {
		sql += " AND t.author_id=" + bind(viewer)
	} else {
		sql += " AND t.visibility='members' AND NOT t.archived"
	}
	if s.Kind != "" {
		sql += " AND t.kind=" + bind(s.Kind)
		// State the invariant explicitly so generic prepared plans can also
		// use the partial index when no post of this type exists.
		if s.Mine && s.Kind != api.Post {
			sql += " AND t.kind<>'post'"
		}
	}
	if s.BoardID != uuid.Nil {
		sql += " AND t.board_id=" + bind(s.BoardID)
	}
	if s.Tag != "" {
		sql += " AND EXISTS (SELECT FROM community.thread_tags x WHERE x.thread_id=t.id AND x.tag_norm=" + bind(s.Tag) + ")"
	}
	if s.BeforeID != uuid.Nil {
		sql += " AND (t.created_at,t.id)<(" + bind(s.Before) + "," + bind(s.BeforeID) + ")"
	}
	sql += " ORDER BY t.created_at DESC,t.id DESC LIMIT " + strconv.Itoa(domain.PageSize+1)
	return sql, args
}

func (s *Store) ListThreads(ctx context.Context, viewer uuid.UUID, selection domain.Selection) ([]domain.ListRow, error) {
	sql, args := listSQL(viewer, selection)
	rows, err := s.db.SQL(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.ListRow, 0, domain.PageSize+1)
	for rows.Next() {
		var row domain.ListRow
		p := &row.Summary
		if err := rows.Scan(&p.ID, &p.Revision, &p.Kind, &p.FeedLabel, &p.Archived, &p.Title, &p.Excerpt, &p.CreatedAt, &p.Board.ID, &p.Board.Name,
			&row.AuthorID, &row.Visibility, &row.Status, &row.BoardEnabled, &p.Tags); err != nil {
			return nil, err
		}
		p.CreatedAt = p.CreatedAt.UTC()
		out = append(out, row)
	}
	return out, rows.Err()
}
