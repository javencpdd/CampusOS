// Package audit appends security-relevant actions inside the caller's transaction.
package audit

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/platform/db"
)

type Actor struct {
	Kind string
	ID   uuid.UUID
}

func Record(ctx context.Context, tx db.Executor, actor Actor, action string, id uuid.UUID, revision int64) error {
	var subject any = actor.ID
	if actor.Kind == "system" && actor.ID == uuid.Nil {
		subject = nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO audit.entries(actor_kind,actor_id,action,resource_id,revision)
 VALUES ($1,$2,$3,$4,$5)`, actor.Kind, subject, action, id, revision)
	return err
}
