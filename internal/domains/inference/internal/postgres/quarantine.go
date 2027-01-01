package postgres

import (
	"context"

	"github.com/campusos/CampusOS/internal/platform/db"
)

func Quarantine(ctx context.Context, m *db.Maintenance) error {
	return m.Apply(ctx,
		db.Change{Name: "inference.admin_scenes", SQL: `UPDATE inference.admin_scenes SET enabled=false,revision=revision+1,approved_by=NULL,changed_at=clock_timestamp() WHERE enabled`},
		db.Change{Name: "inference.admin_runs", SQL: `UPDATE inference.admin_runs SET state=CASE WHEN state='reserved' THEN 'cancelled' ELSE 'unknown' END,
 reason='interrupted',finished_at=clock_timestamp(),revision=revision+1 WHERE state IN ('reserved','sending')`},
		db.Change{Name: "inference.policy", SQL: `UPDATE inference.policy SET
 enabled=false,allow_private=false,revision=revision+1,changed_at=clock_timestamp()
 WHERE enabled`},
		db.Change{Name: "inference.cancelled", SQL: `UPDATE inference.runs SET
 state='cancelled',reason='interrupted',finished_at=clock_timestamp(),revision=revision+1
 WHERE state='reserved'`},
		db.Change{Name: "inference.unknown", SQL: `UPDATE inference.runs SET
 state='unknown',reason='interrupted',finished_at=clock_timestamp(),revision=revision+1
 WHERE state='sending'`},
	)
}
