package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/domain"
)

// Serialize admission and deduplication before testing the quota. A replay
// always reports the first run and can never read a previous answer.
func (s *Store) Existing(ctx context.Context, admin, command uuid.UUID) (api.Result, error) {
	tx := s.db.SQL(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(178260,36)`); err != nil {
		return api.Result{}, err
	}
	var old api.Result
	err := tx.QueryRow(ctx, `SELECT id,state FROM inference.admin_runs WHERE admin_id=$1 AND command_id=$2`, admin, command).Scan(&old.ID, &old.State)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Result{}, nil
	}
	old.Replay = true
	return old, err
}
func (s *Store) Reserve(ctx context.Context, p api.Policy, admin, command uuid.UUID, size int) (uuid.UUID, error) {
	u, err := s.Usage(ctx, admin)
	if err != nil {
		return uuid.Nil, err
	}
	if domain.Remaining(p, u) == 0 {
		return uuid.Nil, api.ErrBudget
	}
	if u.Active >= p.ConcurrentLimit {
		return uuid.Nil, api.ErrBusy
	}
	var id uuid.UUID
	err = s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO inference.admin_runs(command_id,admin_id,scene_revision,model_id,target_digest,provider_id,
 scene_id,day_utc,state,input_bytes,output_tokens,created_at,expires_at)
 SELECT $1,$2,$3,$4,$5,$6,$7,stamp,'reserved',$8,$9,ts,ts+interval '15 seconds'
 FROM (SELECT statement_timestamp() AS ts,(statement_timestamp() AT TIME ZONE 'UTC')::date AS stamp) t
 WHERE stamp=to_date($10,'YYYY-MM-DD') ON CONFLICT(admin_id,command_id) DO NOTHING RETURNING id`,
		command, admin, p.Revision, p.TargetID, p.TargetDigest, p.ProviderID, p.SceneID, size, p.OutputTokens, u.Day).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, api.ErrConflict
	}
	return id, err
}

func (s *Store) Claim(ctx context.Context, id uuid.UUID, p api.Policy) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, `UPDATE inference.admin_runs SET state='sending',revision=revision+1,
 sent_at=clock_timestamp(),expires_at=clock_timestamp()+($3::integer+5)*interval '1 second'
 WHERE id=$1 AND scene_revision=$2 AND state='reserved' AND expires_at>clock_timestamp()
 AND day_utc=(clock_timestamp() AT TIME ZONE 'UTC')::date`, id, p.Revision, p.TimeoutSeconds)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return api.ErrConflict
	}
	return nil
}

func (s *Store) Finish(ctx context.Context, id uuid.UUID, end domain.End) (api.Reference, error) {
	previous := "reserved"
	if end.WasSent() {
		previous = "sending"
	}
	var v api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE inference.admin_runs SET state=$2,reason=$3,output_bytes=$4,revision=revision+1,finished_at=clock_timestamp()
 WHERE id=$1 AND state=$5 AND ($2<>'completed' OR expires_at>clock_timestamp()) RETURNING id,revision`, id, end.State, end.Reason, end.Size, previous).Scan(&v.ID, &v.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, api.ErrConflict
	}
	return v, err
}

func (s *Store) Expired(ctx context.Context, startup bool) ([]api.Record, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT id,state FROM inference.admin_runs
 WHERE state IN ('reserved','sending') AND ($1 OR expires_at<=statement_timestamp())
 ORDER BY expires_at,id LIMIT 32 FOR UPDATE SKIP LOCKED`, startup)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.Record, error) {
		var item api.Record
		err := row.Scan(&item.ID, &item.State)
		return item, err
	})
}
