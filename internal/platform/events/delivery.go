package events

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/platform/db"
)

var (
	ErrEmpty       = errors.New("no due deliveries")
	ErrStale       = errors.New("delivery lease no longer held")
	ErrDead        = errors.New("delivery moved to dead letters")
	ErrUnsupported = errors.New("unsupported event contract")
)

const (
	MaxAttempts = 6
	LeaseTime   = 30 * time.Second
)

// A lease belongs to one consumer and one generation. The database clock
// decides both eligibility and expiration. No caller-provided event data
// is used to reconstruct a delivery when completing it.
type Lease struct {
	ID         uuid.UUID
	Consumer   string
	Generation int64
	Attempts   int
	Until      time.Time
}

func Claim(ctx context.Context, d *db.Database, consumer string) (Lease, error) {
	var lease Lease
	var state string
	err := d.SQL(ctx).QueryRow(ctx, `WITH next AS (
 SELECT id FROM events.deliveries
 WHERE consumer=$1 AND state IN ('ready','leased') AND available_at<=statement_timestamp()
 ORDER BY available_at,id LIMIT 1 FOR UPDATE SKIP LOCKED
 )
 UPDATE events.deliveries d SET
 state=CASE WHEN attempts>=$2 THEN 'dead' ELSE 'leased' END,
 generation=generation+1,
 attempts=least(attempts+1,$2),
 reason=CASE WHEN state='leased' THEN 'expired' ELSE reason END,
 updated_at=clock_timestamp(),
 available_at=clock_timestamp()+$3*interval '1 millisecond'
 FROM next WHERE d.id=next.id
 RETURNING d.id,d.consumer,d.generation,d.attempts,d.available_at,d.state`, consumer, MaxAttempts, LeaseTime.Milliseconds()).
		Scan(&lease.ID, &lease.Consumer, &lease.Generation, &lease.Attempts, &lease.Until, &state)
	if errors.Is(err, pgx.ErrNoRows) {
		return Lease{}, ErrEmpty
	}
	if err != nil {
		return Lease{}, err
	}
	if state == "dead" {
		return Lease{}, ErrDead
	}
	return lease, nil
}

// Handler may perform local transactional work only. External side effects
// belong to a separate intent with its own confirmation protocol.
type Handler func(context.Context, contract.Envelope) error

func consume(ctx context.Context, f Handler, item contract.Envelope) (err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("local event consumer failed")
		}
	}()
	return f(ctx, item)
}

// Complete commits both the consumer effects and the final receipt in the
// same transaction. Redelivery of a completed item cannot enter its handler.
func Complete(ctx context.Context, d *db.Database, l Lease, handle Handler) error {
	if handle == nil {
		return ErrUnsupported
	}
	return d.Within(ctx, func(ctx context.Context) error {
		q := d.SQL(ctx)
		var e contract.Envelope
		err := q.QueryRow(ctx, `SELECT e.event_id,e.name,e.schema_version,e.resource_id,e.resource_version,e.occurred_at,e.correlation_id
 FROM events.deliveries d JOIN events.outbox e ON e.event_id=d.event_id
 WHERE d.id=$1 AND d.consumer=$2 AND d.generation=$3 AND d.state='leased'
 AND d.available_at>clock_timestamp() FOR UPDATE OF d`, l.ID, l.Consumer, l.Generation).
			Scan(&e.EventID, &e.Name, &e.SchemaVersion, &e.ResourceID, &e.ResourceVersion, &e.OccurredAt, &e.CorrelationID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrStale
		}
		if err != nil {
			return err
		}
		if !e.Name.Valid() || e.SchemaVersion != 1 || e.ResourceVersion < 1 || e.ResourceVersion > 1<<53-1 || e.ResourceID == uuid.Nil || e.CorrelationID == uuid.Nil {
			return ErrUnsupported
		}
		if err = consume(ctx, handle, e); err != nil {
			return err
		}
		result, err := q.Exec(ctx, `UPDATE events.deliveries SET state='done',reason='',
 completed_at=clock_timestamp(),updated_at=clock_timestamp()
 WHERE id=$1 AND consumer=$2 AND generation=$3 AND state='leased' AND available_at>clock_timestamp()`, l.ID, l.Consumer, l.Generation)
		if err == nil && result.RowsAffected() != 1 {
			return ErrStale
		}
		return err
	})
}

func Fail(ctx context.Context, d *db.Database, l Lease, cause error) error {
	reason := "failed"
	if errors.Is(cause, ErrUnsupported) {
		reason = "unsupported"
	}
	var state string
	err := d.SQL(ctx).QueryRow(ctx, `UPDATE events.deliveries SET
 state=CASE WHEN attempts>=$4 OR $5='unsupported' THEN 'dead' ELSE 'ready' END,
 reason=$5,updated_at=clock_timestamp(),available_at=clock_timestamp()+power(2,least(attempts-1,8))*interval '1 second'
 WHERE id=$1 AND consumer=$2 AND generation=$3 AND state='leased' AND available_at>clock_timestamp()
 RETURNING state`, l.ID, l.Consumer, l.Generation, MaxAttempts, reason).Scan(&state)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrStale
	}
	if err != nil {
		return err
	}
	if state == "dead" {
		return ErrDead
	}
	return nil
}
