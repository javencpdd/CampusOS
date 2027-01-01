package postgres

import (
	"context"

	api "github.com/campusos/CampusOS/internal/domains/inference/api"
)

func (s *Store) Operations(ctx context.Context) (api.Operations, error) {
	var out api.Operations
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT enabled,
 (SELECT count(*) FROM inference.admin_runs WHERE state IN ('reserved','sending')),
 (SELECT count(*) FROM inference.admin_runs WHERE state='unknown' AND resolution='')
 FROM inference.admin_scenes WHERE scene_id='admin.manual-draft'`).Scan(&out.Enabled, &out.Active, &out.Unknown)
	return out, err
}
