package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type Store struct{ db *db.Database }

func New(d *db.Database) *Store { return &Store{db: d} }

func (s *Store) Policy(ctx context.Context, write bool) (api.Policy, error) {
	var p api.Policy
	lock := " FOR SHARE"
	if write {
		lock = " FOR UPDATE"
	}
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT id, scene_id, revision, enabled, provider_id,model_id,target_digest,
 daily_limit, per_admin, concurrent_limit, timeout_seconds, output_tokens, changed_at
 FROM inference.admin_scenes WHERE scene_id='admin.manual-draft'`+lock).Scan(&p.ID, &p.SceneID, &p.Revision, &p.Enabled, &p.ProviderID, &p.TargetID, &p.TargetDigest,
		&p.DailyLimit, &p.PerAdmin, &p.ConcurrentLimit, &p.TimeoutSeconds, &p.OutputTokens, &p.ChangedAt)
	return p, err
}

func (s *Store) Configure(ctx context.Context, id, actor uuid.UUID, in api.Configure) (api.Reference, error) {
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE inference.admin_scenes SET enabled=$1,model_id=$2,target_digest=$3,provider_id=$10,approved_by=CASE WHEN $1 THEN $11::uuid END,
 daily_limit=$4,per_admin=$5,concurrent_limit=$6,timeout_seconds=$7,output_tokens=$8,revision=revision+1,changed_at=clock_timestamp()
 WHERE id=$12 AND revision=$9 RETURNING id,revision`, in.Enabled, in.TargetID, in.TargetDigest, in.DailyLimit, in.PerAdmin, in.ConcurrentLimit, in.TimeoutSeconds, in.OutputTokens, in.ExpectedRevision, in.ProviderID, actor, id).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, api.ErrConflict
	}
	return ref, err
}

func (s *Store) Usage(ctx context.Context, admin uuid.UUID) (domain.Usage, error) {
	var v domain.Usage
	err := s.db.SQL(ctx).QueryRow(ctx, `WITH today AS (SELECT (statement_timestamp() AT TIME ZONE 'UTC')::date AS day)
 SELECT (SELECT to_char(day,'YYYY-MM-DD') FROM today),count(*),count(*) FILTER(WHERE admin_id=$1),
 (SELECT count(*) FROM inference.admin_runs WHERE state IN ('reserved','sending')),
 (SELECT count(*) FROM inference.admin_runs WHERE state='unknown' AND resolution='')
 FROM inference.admin_runs WHERE day_utc=(SELECT day FROM today) AND state NOT IN ('cancelled','failed') AND resolution<>'unbilled'`, admin).Scan(&v.Day, &v.Total, &v.Personal, &v.Active, &v.Unresolved)
	return v, err
}

func (s *Store) Records(ctx context.Context, open bool, p paging.Position) ([]api.Record, error) {
	filter := ""
	if open {
		filter = " AND state='unknown' AND resolution=''"
	}
	args := []any{paging.Size + 1}
	if !p.Time.IsZero() {
		filter += " AND (created_at,id)<($2,$3)"
		args = append(args, p.Time, p.ID)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT id,revision,model_id,scene_revision,state,reason,input_bytes,output_bytes,created_at,resolution,
 admin_id,provider_id,scene_id,to_char(day_utc,'YYYY-MM-DD'),evidence_id,review_reason,coalesce(reviewed_by::text,''),
 coalesce(to_char(reviewed_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS"Z"'),'')
 FROM inference.admin_runs WHERE true`+filter+" ORDER BY created_at DESC,id DESC LIMIT $1", args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.Record, error) {
		var v api.Record
		err := row.Scan(&v.ID, &v.Revision, &v.TargetID, &v.PolicyRevision, &v.State, &v.Reason, &v.InputBytes, &v.OutputBytes, &v.CreatedAt, &v.Resolution, &v.AdminID, &v.ProviderID, &v.SceneID, &v.Day, &v.EvidenceID, &v.ReviewReason, &v.ReviewedBy, &v.ReviewedAt)
		return v, err
	})
}

func (s *Store) Review(ctx context.Context, id, actor uuid.UUID, in api.Review) (api.Reference, error) {
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE inference.admin_runs SET resolution=$1,reviewed_at=clock_timestamp(),revision=revision+1,reviewed_by=$4,evidence_id=$5,review_reason=$6
 WHERE id=$2 AND revision=$3 AND state='unknown' AND resolution='' RETURNING id,revision`, in.Resolution, id, in.ExpectedRevision, actor, in.EvidenceID, in.Reason).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return ref, api.ErrConflict
	}
	return ref, err
}

func (s *Store) Suspend(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `UPDATE inference.admin_scenes SET enabled=false,approved_by=NULL,revision=revision+1,changed_at=clock_timestamp() WHERE id=$1`, id)
	return err
}
