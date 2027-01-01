package events

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/platform/db"
)

// Backlog reads only outstanding work and dead letters. It is requested
// explicitly in the operator console and never runs on a readiness probe.
type Queue struct {
	Consumer      string `json:"consumer"`
	Ready         int64  `json:"ready"`
	Leased        int64  `json:"leased"`
	Retried       int64  `json:"retried"`
	OldestSeconds int64  `json:"oldestSeconds"`
	Dead          int64  `json:"dead"`
}

func Backlog(ctx context.Context, d *db.Database) ([]Queue, error) {
	rows, err := d.SQL(ctx).Query(ctx, `WITH active AS (
 SELECT d.consumer,count(*) FILTER(WHERE d.state='ready') AS ready,
 count(*) FILTER(WHERE d.state='leased') AS leased,
 count(*) FILTER(WHERE d.attempts>1 OR d.attempts>0 AND d.state='ready') AS retried,
 greatest(0,floor(extract(epoch FROM statement_timestamp()-min(e.occurred_at))))::bigint AS age
 FROM events.deliveries d JOIN events.outbox e ON d.event_id=e.event_id
 WHERE d.state IN ('ready','leased') GROUP BY d.consumer
 ), failures AS (
 SELECT consumer,count(*) AS dead FROM events.deliveries WHERE state='dead' GROUP BY consumer
 )
 SELECT r.consumer,coalesce(a.ready,0),coalesce(a.leased,0),coalesce(a.retried,0),coalesce(a.age,0),coalesce(f.dead,0)
 FROM (SELECT DISTINCT consumer FROM events.routes) r LEFT JOIN active a USING(consumer)
 LEFT JOIN failures f USING(consumer) ORDER BY r.consumer`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Queue, error) {
		var v Queue
		err := row.Scan(&v.Consumer, &v.Ready, &v.Leased, &v.Retried, &v.OldestSeconds, &v.Dead)
		return v, err
	})
}
