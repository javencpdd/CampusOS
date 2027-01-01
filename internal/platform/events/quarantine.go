package events

import (
	"context"

	"github.com/campusos/CampusOS/internal/platform/db"
)

// Invalidate outstanding local leases and park all unconfirmed external
// events, including deliveries that had not yet reached the connector.
func Quarantine(ctx context.Context, m *db.Maintenance) error {
	return m.Apply(ctx,
		db.Change{Name: "events.leases", SQL: `UPDATE events.deliveries SET generation=generation+1,
 state=CASE WHEN consumer='connectors' OR attempts>=$1 THEN 'dead' ELSE 'ready' END,
 reason='expired',available_at=clock_timestamp(),updated_at=clock_timestamp()
 WHERE state='leased' OR (consumer='connectors' AND state='ready')`, Args: []any{MaxAttempts}},
	)
}
