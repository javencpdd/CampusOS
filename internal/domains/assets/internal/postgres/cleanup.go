package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
)

// Pick only due work. Other sweepers can process different objects.
func (s *Store) Due(ctx context.Context) (domain.Object, error) {
	return scan(s.db.SQL(ctx).QueryRow(ctx, "SELECT "+columns+` FROM assets.objects o
 WHERE deadline IS NOT NULL AND deadline<=statement_timestamp()
 ORDER BY deadline,id LIMIT 1 FOR UPDATE OF o SKIP LOCKED`))
}

func (s *Store) Postpone(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `UPDATE assets.objects SET deadline=clock_timestamp()+
 CASE WHEN state='trash' THEN interval '1 hour' ELSE interval '1 minute' END
 WHERE id=$1 AND state IN ('trash','purging','cancelled')`, id)
	return err
}
