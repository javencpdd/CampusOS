package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/moderation/api"
)

// Ownership and board ID are immutable. Read the actor's relationship and
// latest target revision in the same snapshot. Final writes also match
// the case version, so a later report or decision invalidates this read.
func (s *Store) Find(ctx context.Context, id, viewer uuid.UUID) (api.Record, error) {
	var r api.Record
	t := &r.Subject
	var withdrawnBy *uuid.UUID
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT c.id,c.revision,c.board_id,c.target_kind,c.target_id,c.target_revision,c.author_id,c.state,
 EXISTS(SELECT 1 FROM moderation.reports WHERE case_id=c.id AND reporter_id=$2),
 (SELECT actor_id FROM moderation.actions WHERE case_id=c.id AND action='withdraw' ORDER BY case_revision DESC LIMIT 1),
 COALESCE((SELECT target_revision FROM moderation.actions WHERE case_id=c.id ORDER BY case_revision DESC LIMIT 1),c.target_revision)
 FROM moderation.cases c WHERE c.id=$1`, id, viewer).Scan(&r.ID, &r.Revision, &t.BoardID, &t.Kind, &t.ID, &t.Revision, &t.AuthorID, &r.State, &r.Reporter, &withdrawnBy, &r.AppliedRevision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Record{}, api.ErrHidden
	}
	if withdrawnBy != nil {
		r.WithdrawnBy = *withdrawnBy
	}
	return r, err
}

const itemFields = `c.id,c.revision,c.board_id,c.target_kind,c.target_id,c.target_revision,c.state,c.created_at,c.updated_at,
 (SELECT count(*) FROM moderation.reports WHERE case_id=c.id)`

func itemDest(i *api.Item) []any {
	return []any{&i.ID, &i.Revision, &i.BoardID, &i.Target.Kind, &i.Target.ID, &i.Target.Revision, &i.State, &i.CreatedAt, &i.UpdatedAt, &i.Count}
}

func (s *Store) Detail(ctx context.Context, r api.Record) (api.Detail, error) {
	q := s.db.SQL(ctx)
	out := api.Detail{Reports: []api.Reason{}, History: []api.Step{}, CurrentRevision: r.CurrentRevision(), Actions: []string{}}
	err := q.QueryRow(ctx, "SELECT "+itemFields+" FROM moderation.cases c WHERE c.id=$1 AND c.revision=$2 FOR SHARE OF c", r.ID, r.Revision).Scan(itemDest(&out.Case)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Detail{}, api.ErrConflict
	}
	if err != nil {
		return api.Detail{}, err
	}
	rows, err := q.Query(ctx, `SELECT reason,created_at FROM moderation.reports WHERE case_id=$1 ORDER BY created_at,id LIMIT 50`, r.ID)
	if err != nil {
		return api.Detail{}, err
	}
	for rows.Next() {
		var reason api.Reason
		if err = rows.Scan(&reason.Text, &reason.CreatedAt); err != nil {
			rows.Close()
			return api.Detail{}, err
		}
		out.Reports = append(out.Reports, reason)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return api.Detail{}, err
	}
	rows, err = q.Query(ctx, `SELECT actor_kind,action,reason,case_revision,target_revision,created_at
 FROM moderation.actions WHERE case_id=$1 ORDER BY case_revision`, r.ID)
	if err != nil {
		return api.Detail{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var step api.Step
		if err = rows.Scan(&step.ActorKind, &step.Action, &step.Reason, &step.Revision, &step.TargetRevision, &step.CreatedAt); err != nil {
			return api.Detail{}, err
		}
		out.History = append(out.History, step)
	}
	return out, rows.Err()
}
