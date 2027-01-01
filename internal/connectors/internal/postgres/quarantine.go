package postgres

import (
	"context"

	"github.com/campusos/CampusOS/internal/platform/db"
)

func Quarantine(ctx context.Context, m *db.Maintenance) error {
	return m.Apply(ctx,
		db.Change{Name: "connectors.bindings", SQL: `UPDATE connectors.bindings SET
 enabled=false,allow_read=false,revision=revision+1,changed_at=clock_timestamp()
 WHERE enabled`},
		db.Change{Name: "connectors.subscriptions", SQL: `UPDATE connectors.subscriptions SET
 enabled=false,revision=revision+1,changed_at=clock_timestamp()
 WHERE enabled`},
		db.Change{Name: "connectors.attempts", SQL: `UPDATE connectors.attempts SET
 finished_at=clock_timestamp(),result='recovery'
 WHERE finished_at IS NULL`},
		db.Change{Name: "connectors.skipped", SQL: `UPDATE connectors.deliveries SET
 state='skipped',reason='recovery',revision=revision+1
 WHERE state='pending'`},
		db.Change{Name: "connectors.unknown", SQL: `UPDATE connectors.deliveries SET
 state='unknown',reason='recovery',revision=revision+1
 WHERE state IN ('sending','retry')`},
		db.Change{Name: "connectors.mail_discarded", SQL: `UPDATE connectors.mail_queue SET
 state='discarded',sealed=NULL,revision=revision+1
 WHERE state='queued' AND attempts=0`},
		db.Change{Name: "connectors.mail_unknown", SQL: `UPDATE connectors.mail_queue SET
 state='unknown',sealed=NULL,revision=revision+1
 WHERE state IN ('queued','sending') AND attempts>0`},
	)
}
