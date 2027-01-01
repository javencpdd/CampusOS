package postgres

import (
	"context"
	"github.com/campusos/CampusOS/internal/domains/identity/api"

	"github.com/google/uuid"
)

// DisplayNames returns only active public user names. No login, credential or
// administrator identity is included. Callers supply already authorized IDs.
func (s *Store) DisplayNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT id,display_name FROM identity.accounts
 WHERE kind='user' AND enabled AND id=ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var name string
		if err = rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

func (s *Store) UpdateName(ctx context.Context, id uuid.UUID, name string) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, `UPDATE identity.accounts SET display_name=$2 WHERE id=$1 AND enabled AND kind='user'`, id, name)
	if err == nil && tag.RowsAffected() != 1 {
		return api.ErrUnauthenticated
	}
	return err
}
