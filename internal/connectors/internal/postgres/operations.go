package postgres

import (
	"context"

	api "github.com/campusos/CampusOS/internal/connectors/api"
)

func (s *Store) Operations(ctx context.Context) (api.Operations, error) {
	var out api.Operations
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT
 (SELECT count(*) FROM connectors.deliveries WHERE state IN ('pending','sending','retry')),
 (SELECT count(*) FROM connectors.deliveries WHERE state='unknown' AND resolution=''),
 (SELECT count(*) FROM connectors.mail_queue WHERE state IN ('queued','sending')),
 (SELECT count(*) FROM connectors.mail_queue WHERE state='unknown' AND resolution='')`).Scan(
		&out.PendingHooks, &out.UnknownHooks, &out.PendingMail, &out.UnknownMail)
	return out, err
}
