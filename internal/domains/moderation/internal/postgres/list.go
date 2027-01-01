package postgres

import (
	"context"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s *Store) Queue(ctx context.Context, a identity.Actor, board uuid.UUID, history bool, p paging.Position) ([]api.Item, error) {
	// All values are bound. Personal conflicts are removed before pagination.
	sql := "SELECT " + itemFields + " FROM moderation.cases c WHERE board_id=$1"
	if history {
		sql += " AND state IN ('dismissed','withdrawn','restored','upheld')"
	} else if a.Is(identity.User) {
		sql += " AND state='pending'"
	} else {
		sql += " AND state IN ('pending','escalated','appealed')"
	}
	args := []any{board, paging.Size + 1}
	if p.ID != uuid.Nil {
		sql += " AND (c.created_at,c.id)<($3,$4)"
		args = append(args, p.Time, p.ID)
	}
	if a.Is(identity.User) {
		viewer := "$3"
		if p.ID != uuid.Nil {
			viewer = "$5"
		}
		sql += " AND c.author_id<>" + viewer + " AND NOT EXISTS (SELECT 1 FROM moderation.reports WHERE case_id=c.id AND reporter_id=" + viewer + ")"
		args = append(args, a.ID)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, sql+" ORDER BY c.created_at DESC,c.id DESC LIMIT $2", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.Item{}
	for rows.Next() {
		var i api.Item
		if err = rows.Scan(itemDest(&i)...); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func (s *Store) Personal(ctx context.Context, actor uuid.UUID, reports bool, p paging.Position) ([]api.Personal, error) {
	// Reports expose only the user's own text. The author sees the public
	// reason for withdrawal and the result of any appeal, not reporter notes.
	sql := "SELECT " + itemFields
	if reports {
		sql += `,r.reason FROM moderation.cases c JOIN moderation.reports r ON r.case_id=c.id WHERE r.reporter_id=$1`
	} else {
		sql += `,(SELECT action.reason FROM moderation.actions action WHERE action.case_id=c.id
 AND action.action IN ('withdraw','restore','uphold') ORDER BY case_revision DESC LIMIT 1)
 FROM moderation.cases c WHERE c.author_id=$1 AND c.state IN ('withdrawn','appealed','restored','upheld')`
	}
	args := []any{actor, paging.Size + 1}
	if p.ID != uuid.Nil {
		sql += " AND (c.created_at,c.id)<($3,$4)"
		args = append(args, p.Time, p.ID)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, sql+" ORDER BY c.created_at DESC,c.id DESC LIMIT $2", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.Personal{}
	for rows.Next() {
		var i api.Personal
		if err = rows.Scan(append(itemDest(&i.Item), &i.Reason)...); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}
