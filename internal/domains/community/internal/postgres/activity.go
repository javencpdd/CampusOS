package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

func (s *Store) Activity(ctx context.Context, viewer, id uuid.UUID, kind string, write bool) (api.Activity, error) {
	lock := " FOR SHARE OF t"
	if write {
		lock = " FOR UPDATE OF t"
	}
	var out api.Activity
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT t.id,t.revision,t.author_id,t.author_id=$2,t.archived
 FROM community.threads t JOIN community.boards b ON b.id=t.board_id
 WHERE t.id=$1 AND t.kind=$3 AND t.status='published' AND t.visibility='members' AND b.enabled
 FOR SHARE OF b`+lock, id, viewer, kind).Scan(&out.ID, &out.Revision, &out.AuthorID, &out.Mine, &out.Archived)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Activity{}, api.ErrNotFound
	}
	return out, err
}

// Updating the feed does not rewrite the reported text or its revision.
func (s *Store) SetActivity(ctx context.Context, post api.Reference, kind string, in api.FeedUpdate) error {
	result, err := s.db.SQL(ctx).Exec(ctx, `UPDATE community.threads SET feed_label=$4,archived=$5
 WHERE id=$1 AND revision=$2 AND kind=$3 AND visibility='members' AND status='published' AND NOT archived`,
		post.ID, post.Revision, kind, in.Label, in.Archived)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return api.ErrConflict
	}
	return nil
}
