// Package events persists typed references. No content, credentials or
// authority to read the referenced object travels in an event.
package events

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/platform/db"
)

func Append(ctx context.Context, tx db.Executor, name contract.Name, id uuid.UUID, revision int64, correlation uuid.UUID) error {
	if !name.Valid() || revision < 1 || revision > 1<<53-1 || id == uuid.Nil || correlation == uuid.Nil {
		return errors.New("invalid event")
	}
	_, err := tx.Exec(ctx, `WITH emitted AS (
 INSERT INTO events.outbox(name,schema_version,resource_id,resource_version,correlation_id)
 VALUES($1,1,$2,$3,$4) RETURNING event_id,name
 ) INSERT INTO events.deliveries(event_id,consumer)
 SELECT e.event_id,r.consumer FROM emitted e JOIN events.routes r ON r.event_name=e.name`, string(name), id, revision, correlation)
	return err
}
