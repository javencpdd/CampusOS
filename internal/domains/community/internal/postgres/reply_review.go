package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

func (s *Store) replySubject(ctx context.Context, id uuid.UUID, write bool) (api.Evidence, error) {
	e := api.Evidence{Kind: "reply"}
	lock := " FOR SHARE OF r"
	if write {
		lock = " FOR UPDATE OF r"
	}
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT r.id,r.revision,t.board_id,r.author_id,r.status='published',t.title,r.body
 FROM community.replies r JOIN community.threads t ON t.id=r.thread_id JOIN community.boards b ON b.id=t.board_id
 WHERE r.id=$1 AND t.visibility='members' AND t.status='published' AND b.enabled FOR SHARE OF b,t`+lock, id).
		Scan(&e.ID, &e.Revision, &e.BoardID, &e.AuthorID, &e.Published, &e.Title, &e.Body)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Evidence{}, api.ErrNotFound
	}
	return e, err
}
func (s *Store) setReplyPublication(ctx context.Context, e api.Evidence, old, next string) (api.Reference, error) {
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE community.replies r SET status=$6,revision=r.revision+1,updated_at=clock_timestamp()
 FROM community.threads t WHERE r.thread_id=t.id AND r.id=$1 AND t.board_id=$2 AND r.author_id=$3
 AND r.revision=$4 AND r.status=$5 AND t.visibility='members' AND t.status='published' RETURNING r.id,r.revision`,
		e.ID, e.BoardID, e.AuthorID, e.Revision, old, next).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, api.ErrConflict
	}
	return ref, err
}
