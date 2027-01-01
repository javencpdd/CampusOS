package postgres

import (
	"context"

	"github.com/campusos/CampusOS/internal/platform/db"
)

func Quarantine(ctx context.Context, m *db.Maintenance) error {
	return m.Apply(ctx,
		db.Change{Name: "knowledge.documents", SQL: `UPDATE knowledge.document_grants SET
 mode='off',revision=revision+1,changed_at=clock_timestamp()
 WHERE mode<>'off'`},
		db.Change{Name: "knowledge.permits", SQL: `UPDATE knowledge.answer_permits SET
 revoked_at=greatest(clock_timestamp(),consumed_at,approved_at),revision=revision+1
 WHERE revoked_at IS NULL`},
	)
}
