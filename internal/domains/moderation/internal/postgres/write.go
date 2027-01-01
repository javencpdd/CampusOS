package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Store struct{ db *db.Database }

func New(database *db.Database) *Store { return &Store{database} }

func (s *Store) File(ctx context.Context, actor identity.Actor, target api.Subject, reason string) (api.Version, error) {
	var ref api.Version
	q := s.db.SQL(ctx)
	// Target version and ownership were locked by community. A new complaint
	// changes the case version even when the target did not change.
	err := q.QueryRow(ctx, `INSERT INTO moderation.cases AS c(board_id,target_kind,target_id,target_revision,author_id)
 VALUES($1,$2,$3,$4,$5)
 ON CONFLICT(target_kind,target_id,target_revision) WHERE state IN ('pending','escalated','appealed')
 DO UPDATE SET updated_at=clock_timestamp(),revision=c.revision+1
 WHERE c.board_id=EXCLUDED.board_id AND c.author_id=EXCLUDED.author_id AND c.state IN ('pending','escalated')
 RETURNING c.id,c.revision`, target.BoardID, target.Kind, target.ID, target.Revision, target.AuthorID).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Version{}, api.ErrConflict
	}
	if err != nil {
		return api.Version{}, err
	}
	tag, err := q.Exec(ctx, `INSERT INTO moderation.reports(case_id,reporter_id,reason) VALUES ($1,$2,$3)
 ON CONFLICT(case_id,reporter_id) DO NOTHING`, ref.ID, actor.ID, reason)
	if err == nil && tag.RowsAffected() != 1 {
		return api.Version{}, api.ErrConflict
	}
	return ref, err
}

func (s *Store) Apply(ctx context.Context, actor identity.Actor, r api.Record, in api.Decision, next api.State, revision int64) (api.Version, error) {
	q := s.db.SQL(ctx)
	var out api.Version
	err := q.QueryRow(ctx, `UPDATE moderation.cases SET state=$3,revision=revision+1,updated_at=clock_timestamp()
 WHERE id=$1 AND revision=$2 AND state=$4 RETURNING id,revision`, r.ID, r.Revision, next, r.State).Scan(&out.ID, &out.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Version{}, api.ErrConflict
	}
	if err != nil {
		return api.Version{}, err
	}
	_, err = q.Exec(ctx, `INSERT INTO moderation.actions(case_id,actor_kind,actor_id,action,reason,case_revision,target_revision)
 VALUES ($1,$2,$3,$4,$5,$6,$7)`, out.ID, actor.Kind, actor.ID, in.Action, in.Reason, out.Revision, revision)
	return out, err
}
