package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/connectors/api"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

func (s *Store) Subscriptions(ctx context.Context) ([]api.Subscription, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT id,revision,endpoint_id,endpoint_digest,collection_id,collection_revision,idempotent,enabled,changed_at
 FROM connectors.subscriptions ORDER BY endpoint_id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (api.Subscription, error) {
		var v api.Subscription
		err := r.Scan(&v.ID, &v.Revision, &v.EndpointID, &v.EndpointDigest, &v.Collection.ID, &v.Collection.Revision, &v.Idempotent, &v.Enabled, &v.ChangedAt)
		return v, err
	})
}

func (s *Store) Subscribe(ctx context.Context, in api.Subscribe, idempotent bool) (api.Reference, error) {
	args := []any{in.EndpointID, in.EndpointDigest, in.Collection.ID, in.Collection.Revision, idempotent}
	if in.ExpectedRevision == 0 {
		return change(s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO connectors.subscriptions
    (endpoint_id,endpoint_digest,collection_id,collection_revision,idempotent)
    VALUES ($1,$2,$3,$4,$5) ON CONFLICT(endpoint_id) DO NOTHING RETURNING id,revision`, args...))
	}
	return change(s.db.SQL(ctx).QueryRow(ctx, `UPDATE connectors.subscriptions SET endpoint_digest=$2,
    collection_id=$3,collection_revision=$4,idempotent=$5,revision=revision+1,enabled=true,changed_at=clock_timestamp()
    WHERE endpoint_id=$1 AND revision=$6 RETURNING id,revision`, append(args, in.ExpectedRevision)...))
}

func (s *Store) Unsubscribe(ctx context.Context, id uuid.UUID, rev int64) (api.Reference, error) {
	return change(s.db.SQL(ctx).QueryRow(ctx, `UPDATE connectors.subscriptions SET enabled=false,revision=revision+1,changed_at=clock_timestamp()
    WHERE id=$1 AND revision=$2 AND enabled RETURNING id,revision`, id, rev))
}

// Enqueue at most one intent per approval and original event. A later
// subscription must never receive the backlog of a previous approval.
func (s *Store) Stage(ctx context.Context, e contract.Envelope, scope knowledge.Reference) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `INSERT INTO connectors.deliveries
    (subscription_id,subscription_revision,endpoint_id,endpoint_digest,idempotent,event_id,occurred_at,
     collection_id,collection_revision,material_id,material_revision)
    SELECT id,revision,endpoint_id,endpoint_digest,idempotent,$1,$2,collection_id,collection_revision,$5,$6
    FROM connectors.subscriptions WHERE collection_id=$3 AND collection_revision=$4 AND enabled AND changed_at<=$2
    ON CONFLICT(subscription_id,event_id) DO NOTHING`, e.EventID, e.OccurredAt, scope.ID, scope.Revision, e.ResourceID, e.ResourceVersion)
	return err
}
