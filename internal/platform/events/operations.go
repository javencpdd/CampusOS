package events

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/db"
)

// Status contains counts and operational references, never event bodies.
type Status struct {
	Consumer string
	State    string
	Total    int64
}
type Failure struct {
	ID         uuid.UUID
	Consumer   string
	Generation int64
	Attempts   int
	Reason     string
}

func Overview(ctx context.Context, d *db.Database) ([]Status, []Failure, error) {
	q := d.SQL(ctx)
	rows, err := q.Query(ctx, "SELECT consumer,state,count(*) FROM events.deliveries GROUP BY consumer,state ORDER BY consumer,state")
	if err != nil {
		return nil, nil, err
	}
	totals := []Status{}
	for rows.Next() {
		var v Status
		if err = rows.Scan(&v.Consumer, &v.State, &v.Total); err != nil {
			rows.Close()
			return nil, nil, err
		}
		totals = append(totals, v)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, nil, err
	}
	rows, err = q.Query(ctx, `SELECT id,consumer,generation,attempts,reason FROM events.deliveries
 WHERE state='dead' ORDER BY updated_at DESC,id DESC LIMIT 50`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	failed := []Failure{}
	for rows.Next() {
		var v Failure
		if err = rows.Scan(&v.ID, &v.Consumer, &v.Generation, &v.Attempts, &v.Reason); err != nil {
			return nil, nil, err
		}
		failed = append(failed, v)
	}
	return totals, failed, rows.Err()
}

// Replay is restricted to the local operator command. It cannot enqueue
// an acknowledged event or reset the generation of a relinquished lease.
func Replay(ctx context.Context, d *db.Database, id uuid.UUID, generation int64) error {
	if id == uuid.Nil || generation < 1 {
		return ErrStale
	}
	return d.Within(ctx, func(ctx context.Context) error {
		q := d.SQL(ctx)
		tag, err := q.Exec(ctx, `UPDATE events.deliveries SET state='ready',generation=generation+1,attempts=0,
 available_at=clock_timestamp(),updated_at=clock_timestamp(),reason=''
 WHERE id=$1 AND generation=$2 AND state='dead'`, id, generation)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrStale
		}
		return audit.Record(ctx, q, audit.Actor{Kind: "system"}, "events.replay", id, generation+1)
	})
}
