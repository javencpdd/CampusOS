package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
)

const tagsSQL = `ARRAY(SELECT g.display FROM community.thread_tags g WHERE g.thread_id=t.id ORDER BY g.tag_norm)`

func (s *Store) ReplaceTags(ctx context.Context, id uuid.UUID, tags []domain.Tag) error {
	q := s.db.SQL(ctx)
	if _, err := q.Exec(ctx, `DELETE FROM community.thread_tags WHERE thread_id=$1`, id); err != nil || len(tags) == 0 {
		return err
	}
	names, labels := make([]string, len(tags)), make([]string, len(tags))
	for i, t := range tags {
		names[i], labels[i] = t.Norm, t.Display
	}
	_, err := q.Exec(ctx, `INSERT INTO community.thread_tags(thread_id,tag_norm,display)
 SELECT $1,k,v FROM unnest($2::text[],$3::text[]) AS g(k,v)`, id, names, labels)
	return err
}

// Read no title or body on a write-only grant. Rechecking current ownership
// and visibility on replay prevents stale receipts from revealing private IDs.
func (s *Store) LockEditable(ctx context.Context, id, author uuid.UUID) (uuid.UUID, error) {
	var board uuid.UUID
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT b.id FROM community.threads t JOIN community.boards b ON b.id=t.board_id
 WHERE t.id=$1 AND t.author_id=$2 AND t.kind='post' AND t.status='published' AND NOT t.archived AND b.enabled
 FOR SHARE OF b FOR NO KEY UPDATE OF t`, id, author).Scan(&board)
	if errors.Is(err, pgx.ErrNoRows) {
		err = api.ErrNotFound
	}
	return board, err
}
func (s *Store) EditPost(ctx context.Context, id, author uuid.UUID, in api.EditPost) (api.Reference, error) {
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE community.threads SET title=coalesce($4,title),body=coalesce($5,body),
 revision=revision+1,updated_at=clock_timestamp()
 WHERE id=$1 AND author_id=$2 AND revision=$3 AND status='published' AND kind='post' AND NOT archived
 RETURNING id,revision`, id, author, in.ExpectedRevision, in.Title, in.Body).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		err = api.ErrConflict
	}
	return ref, err
}
