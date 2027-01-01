package postgres

import (
	"context"

	"github.com/campusos/CampusOS/internal/platform/db"
)

func Quarantine(ctx context.Context, m *db.Maintenance) error {
	return m.Apply(ctx,
		db.Change{Name: "identity.personal_policy", SQL: `UPDATE identity.personal_policy SET enabled=false,revision=revision+1,epoch=epoch+1,changed_at=clock_timestamp() WHERE enabled`},
		db.Change{Name: "identity.personal_keys", SQL: `UPDATE identity.personal_keys SET revoked_at=clock_timestamp(),revision=revision+1 WHERE revoked_at IS NULL`},
		db.Change{Name: "identity.personal_tokens", SQL: `DELETE FROM identity.personal_tokens`},
		db.Change{Name: "identity.personal_downloads", SQL: `DELETE FROM identity.personal_downloads`},
		db.Change{Name: "identity.sessions", SQL: `UPDATE identity.sessions SET
 revoked_at=clock_timestamp()
 WHERE revoked_at IS NULL`},
		db.Change{Name: "identity.challenges", SQL: `UPDATE identity.challenges SET
 canceled_at=clock_timestamp()
 WHERE consumed_at IS NULL AND canceled_at IS NULL`},
		db.Change{Name: "identity.registration_challenges", SQL: `UPDATE identity.registration_challenges SET
 canceled_at=clock_timestamp()
 WHERE consumed_at IS NULL AND canceled_at IS NULL`},
		db.Change{Name: "identity.contacts", SQL: `UPDATE identity.recovery_contacts SET
 enabled=false
 WHERE enabled`},
	)
}
