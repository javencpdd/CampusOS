package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s *Store) Deliveries(ctx context.Context, open bool, p paging.Position) ([]api.Delivery, error) {
	query := `SELECT d.id,d.revision,d.subscription_id,d.subscription_revision,d.endpoint_id,d.endpoint_digest,d.idempotent,
    d.event_id,d.collection_id,d.collection_revision,d.material_id,d.material_revision,d.state,d.reason,d.resolution,
    d.created_at,d.available_at,COALESCE((SELECT jsonb_agg(jsonb_build_object(
     'generation',a.generation,'startedAt',a.started_at,'result',a.result,'httpStatus',a.http_status) ORDER BY a.generation)
     FROM connectors.attempts a WHERE a.delivery_id=d.id),'[]'::jsonb)
    FROM connectors.deliveries d WHERE true`
	args := []any{paging.Size + 1}
	if open {
		query += ` AND state='unknown' AND resolution=''`
	}
	if p.ID != uuid.Nil {
		query += ` AND (created_at,id)<($2,$3)`
		args = append(args, p.Time, p.ID)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, query+` ORDER BY created_at DESC,id DESC LIMIT $1`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (api.Delivery, error) {
		var v api.Delivery
		err := r.Scan(&v.ID, &v.Revision, &v.Subscription.ID, &v.Subscription.Revision, &v.EndpointID, &v.EndpointDigest, &v.Idempotent, &v.EventID,
			&v.Collection.ID, &v.Collection.Revision, &v.Material.ID, &v.Material.Revision, &v.State, &v.Reason, &v.Resolution, &v.CreatedAt, &v.AvailableAt, &v.History)
		return v, err
	})
}
