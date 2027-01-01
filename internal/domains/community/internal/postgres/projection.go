package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

// The same thread row orders edits, complaints and disposition changes.
// Neither the board nor audience is supplied by an editorial update.
func (s *Store) EditProjection(ctx context.Context, author uuid.UUID, in api.Edit) (api.Reference, error) {
	var v api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE community.threads t SET title=$2,body=$3,
 revision=t.revision+1,updated_at=clock_timestamp()
 WHERE t.id=$1 AND t.revision=$4 AND t.author_id=$5 AND t.kind=$6 AND t.status='published'
 AND EXISTS (SELECT 1 FROM community.boards b WHERE b.id=t.board_id AND b.enabled FOR SHARE)
 RETURNING t.id,t.revision`, in.ID, in.Title, in.Body, in.Revision, author, in.Kind).Scan(&v.ID, &v.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, api.ErrConflict
	}
	return v, err
}

// LockOwned is also checked on receipt replay. A stale revision alone
// does not invalidate a receipt, but loss of current access does.
func (s *Store) LockOwned(ctx context.Context, author, id uuid.UUID, kind string) error {
	var found bool
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT true FROM community.threads t
 JOIN community.boards b ON t.board_id=b.id
 WHERE t.id=$1 AND t.author_id=$2 AND t.kind=$3 AND t.status='published' AND b.enabled
 FOR SHARE OF b FOR UPDATE OF t`, id, author, kind).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ErrNotFound
	}
	return err
}
