package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/moderation/api"
)

func (s *Store) NoticeRecipients(ctx context.Context, id uuid.UUID, revision int64) (api.Recipients, error) {
	var out api.Recipients
	var author *uuid.UUID
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT CASE WHEN c.state<>'dismissed' THEN c.author_id END,
 ARRAY(SELECT reporter_id FROM moderation.reports r WHERE r.case_id=c.id ORDER BY r.reporter_id)
 FROM moderation.cases c WHERE c.id=$1 AND c.revision=$2 AND c.state IN ('dismissed','withdrawn','restored','upheld')`,
		id, revision).Scan(&author, &out.Reporters)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Recipients{}, nil
	}
	if author != nil {
		out.Author = *author
	}
	return out, err
}

func (s *Store) Outcomes(ctx context.Context, viewer uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]api.Outcome, error) {
	out := map[uuid.UUID]api.Outcome{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT c.id,c.revision,c.state,c.author_id=$1 FROM moderation.cases c
 WHERE c.id=ANY($2::uuid[]) AND c.state IN ('dismissed','withdrawn','restored','upheld')
 AND ((c.author_id=$1 AND c.state<>'dismissed')
 OR EXISTS(SELECT 1 FROM moderation.reports r WHERE r.case_id=c.id AND r.reporter_id=$1))`, viewer, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var o api.Outcome
		if err = rows.Scan(&id, &o.Revision, &o.State, &o.Author); err != nil {
			return nil, err
		}
		out[id] = o
	}
	return out, rows.Err()
}
