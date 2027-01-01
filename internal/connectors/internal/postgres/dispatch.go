package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/events"
)

const lease = 30 * time.Second

// Lock one due intent until its local transition is committed. The network
// is never contacted under a transaction, row lock or connection lease.
func (s *Store) Next(ctx context.Context) (domain.Job, error) {
	var j domain.Job
	v := &j.Publication
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT id,subscription_id,subscription_revision,endpoint_id,endpoint_digest,
    idempotent,event_id,occurred_at,collection_id,collection_revision,material_id,material_revision,state,attempts
    FROM connectors.deliveries WHERE state IN ('pending','retry','sending') AND available_at<=statement_timestamp()
    ORDER BY available_at,id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&j.ID, &j.Subscription.ID, &j.Subscription.Revision,
		&j.Scope.EndpointID, &j.Scope.EndpointDigest, &j.Idempotent, &v.EventID, &v.OccurredAt, &j.Scope.Collection.ID, &j.Scope.Collection.Revision,
		&v.Material.ID, &v.Material.Revision, &j.State, &j.Generation)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Job{}, events.ErrEmpty
	}
	if err != nil {
		return domain.Job{}, err
	}
	v.Name = "knowledge.material.published"
	v.Version = 1
	v.DeliveryID = j.ID
	v.OccurredAt = v.OccurredAt.UTC()
	v.Collection = j.Scope.Collection
	return j, nil
}

func (s *Store) Approved(ctx context.Context, j domain.Job) (bool, error) {
	var ok bool
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT true FROM connectors.subscriptions
    WHERE id=$1 AND revision=$2 AND endpoint_id=$3 AND endpoint_digest=$4 AND collection_id=$5
    AND collection_revision=$6 AND idempotent=$7 AND enabled FOR SHARE`,
		j.Subscription.ID, j.Subscription.Revision, j.Scope.EndpointID, j.Scope.EndpointDigest, j.Scope.Collection.ID, j.Scope.Collection.Revision, j.Idempotent).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return ok, err
}

func (s *Store) Held(ctx context.Context, j domain.Job) (bool, error) {
	var ok bool
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT true FROM connectors.deliveries
    WHERE id=$1 AND state='sending' AND attempts=$2 AND available_at>clock_timestamp() FOR SHARE`, j.ID, j.Generation).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return ok, err
}

func (s *Store) Skip(ctx context.Context, j domain.Job) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, `UPDATE connectors.deliveries SET state=CASE WHEN attempts=0 THEN 'skipped' ELSE 'unknown' END,
    reason='inactive',revision=revision+1 WHERE id=$1 AND state IN ('pending','retry') AND attempts=$2`, j.ID, j.Generation)
	if err == nil && tag.RowsAffected() != 1 {
		return events.ErrStale
	}
	return err
}

func (s *Store) Begin(ctx context.Context, j domain.Job) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, `WITH claimed AS (
    UPDATE connectors.deliveries SET state='sending',revision=revision+1,attempts=attempts+1,reason='',
    available_at=clock_timestamp()+$3*interval '1 millisecond'
    WHERE id=$1 AND state IN ('pending','retry') AND attempts=$2
    RETURNING id,attempts
    ) INSERT INTO connectors.attempts(delivery_id,generation) SELECT id,attempts FROM claimed`, j.ID, j.Generation, lease.Milliseconds())
	if err == nil && tag.RowsAffected() != 1 {
		return events.ErrStale
	}
	return err
}

func (s *Store) Finish(ctx context.Context, j domain.Job, out domain.Outcome) error {
	tx := s.db.SQL(ctx)
	tag, err := tx.Exec(ctx, `UPDATE connectors.deliveries SET state=$3,reason=$4,revision=revision+1,
    available_at=clock_timestamp()+$5*interval '1 millisecond'
    WHERE id=$1 AND attempts=$2 AND state='sending' AND (available_at<=clock_timestamp())=$6`,
		j.ID, j.Generation, out.State, out.Reason, out.Delay.Milliseconds(), out.Result == "expired")
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return events.ErrStale
	}
	tag, err = tx.Exec(ctx, `UPDATE connectors.attempts SET finished_at=clock_timestamp(),result=$3,http_status=$4
    WHERE delivery_id=$1 AND generation=$2 AND finished_at IS NULL`, j.ID, j.Generation, out.Result, out.Status)
	if err == nil && tag.RowsAffected() != 1 {
		return events.ErrStale
	}
	return err
}

func (s *Store) Review(ctx context.Context, id uuid.UUID, in api.Review) (api.Reference, error) {
	return change(s.db.SQL(ctx).QueryRow(ctx, `UPDATE connectors.deliveries SET resolution=$3,revision=revision+1,reviewed_at=clock_timestamp()
    WHERE id=$1 AND revision=$2 AND state='unknown' AND resolution='' RETURNING id,revision`, id, in.ExpectedRevision, in.Resolution))
}
