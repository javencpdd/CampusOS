package postgres

import (
	"context"
	"strconv"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *Store) PersonalBoards(ctx context.Context, allowed identity.ResourceSet, filter uuid.UUID) ([]api.Board, error) {
	sql := `SELECT id,name FROM community.boards WHERE enabled`
	var args []any
	switch {
	case filter != uuid.Nil:
		if !allowed.Allows(filter) {
			return nil, api.ErrNotFound
		}
		sql += " AND id=$1"
		args = []any{filter}
	case !allowed.All:
		sql += " AND id=ANY($1::uuid[])"
		args = []any{allowed.IDs}
	}
	rows, err := s.db.SQL(ctx).Query(ctx, sql+" ORDER BY id FOR SHARE", args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[api.Board])
}

func (s *Store) TagChoices(ctx context.Context, boards []uuid.UUID, after string, limit int) ([]api.TagChoice, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT g.tag_norm,min(g.display COLLATE "C")
 FROM community.thread_tags g JOIN community.threads t ON t.id=g.thread_id
 JOIN community.boards b ON b.id=t.board_id
 WHERE b.enabled AND t.board_id=ANY($1::uuid[]) AND t.visibility='members'
 AND t.status='published' AND NOT t.archived AND g.tag_norm>$2
 GROUP BY g.tag_norm ORDER BY g.tag_norm LIMIT $3`, boards, after, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[api.TagChoice])
}

// Personal reads never rely on a browser session or moderation privileges.
// A non-nil set of IDs is a bounded detail or index verification read.
func (s *Store) PersonalPosts(ctx context.Context, viewer uuid.UUID, sel api.PostSelection, after paging.Position, ids []uuid.UUID) ([]api.LivePost, error) {
	sql := `SELECT t.id,t.revision,t.kind,t.title,t.body,t.visibility,t.created_at,t.updated_at,t.archived,
 b.id,b.name,b.revision,` + tagsSQL + ` FROM community.threads t JOIN community.boards b ON b.id=t.board_id
 WHERE b.enabled AND t.status='published' AND t.board_id=ANY($1::uuid[])`
	args := []any{sel.Boards}
	bind := func(v any) string { args = append(args, v); return "$" + strconv.Itoa(len(args)) }
	if sel.Mine {
		sql += " AND t.author_id=" + bind(viewer)
	} else {
		sql += " AND t.visibility='members' AND NOT t.archived"
	}
	if sel.Tag != "" {
		sql += " AND EXISTS (SELECT FROM community.thread_tags x WHERE x.thread_id=t.id AND x.tag_norm=" + bind(sel.Tag) + ")"
	}
	if ids != nil {
		sql += " AND t.id=ANY(" + bind(ids) + "::uuid[]) ORDER BY t.id"
	} else {
		if after.ID != uuid.Nil {
			sql += " AND (t.created_at,t.id)<(" + bind(after.Time) + "," + bind(after.ID) + ")"
		}
		sql += " ORDER BY t.created_at DESC,t.id DESC LIMIT " + bind(sel.Limit+1)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, sql+" FOR SHARE OF b,t", args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.LivePost, error) {
		var p api.LivePost
		err := row.Scan(&p.ID, &p.Revision, &p.Kind, &p.Title, &p.Body, &p.Visibility, &p.CreatedAt, &p.UpdatedAt, &p.Archived,
			&p.Board.ID, &p.Board.Name, &p.BoardRevision, &p.Tags)
		p.CreatedAt, p.UpdatedAt = p.CreatedAt.UTC(), p.UpdatedAt.UTC()
		p.Link = "/threads/" + p.ID.String()
		body := []rune(p.Body)
		p.Excerpt = string(body[:min(140, len(body))])
		return p, err
	})
}
