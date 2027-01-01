package install

import (
	"context"

	"github.com/campusos/CampusOS/internal/platform/db"
)

func Quarantine(ctx context.Context, m *db.Maintenance) error {
	return m.Apply(ctx,
		db.Change{Name: "extensions.admin_approvals", SQL: `UPDATE extensions.admin_approvals SET active=false WHERE active`},
		db.Change{Name: "extensions.admin_installations", SQL: `UPDATE extensions.admin_installations SET status='disabled',grant_epoch=grant_epoch+1,revision=revision+1 WHERE status IN ('enabled','approved')`},
		db.Change{Name: "extensions.permissions", SQL: `DELETE FROM extensions.permissions`},
		db.Change{Name: "extensions.consents", SQL: `UPDATE extensions.consents SET
 allowed=false,revision=revision+1
 WHERE allowed`},
		db.Change{Name: "extensions.installations", SQL: `UPDATE extensions.installations SET
 status='disabled',revision=revision+1
 WHERE status='enabled'`},
	)
}
