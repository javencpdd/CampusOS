package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
)

func (s *Store) Add(ctx context.Context, b api.Binding) error {
	_, err := s.db.SQL(ctx).Exec(ctx, "INSERT INTO assets.bindings(id,source,object_id) VALUES($1,$2,$3)", b.ID, b.Source, b.ObjectID)
	return err
}

func (s *Store) Drop(ctx context.Context, b api.Binding) error {
	result, err := s.db.SQL(ctx).Exec(ctx, "DELETE FROM assets.bindings WHERE id=$1 AND source=$2 AND object_id=$3", b.ID, b.Source, b.ObjectID)
	if err == nil && result.RowsAffected() != 1 {
		return api.ErrNotFound
	}
	return err
}

func (s *Store) Bound(ctx context.Context, b api.Binding) (domain.Object, error) {
	return scan(s.db.SQL(ctx).QueryRow(ctx, "SELECT "+columns+` FROM assets.objects o
 JOIN assets.bindings b ON b.object_id=o.id WHERE b.id=$1 AND b.source=$2 AND b.object_id=$3`, b.ID, b.Source, b.ObjectID))
}

func (s *Store) Linked(ctx context.Context, id uuid.UUID) (bool, error) {
	var bound bool
	err := s.db.SQL(ctx).QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM assets.bindings WHERE object_id=$1)", id).Scan(&bound)
	return bound, err
}
