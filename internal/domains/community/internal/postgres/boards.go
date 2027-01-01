package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

func (s *Store) ManagedBoards(ctx context.Context) (api.Administration, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, "SELECT id,name,enabled,revision FROM community.boards ORDER BY name,id")
	if err != nil {
		return api.Administration{}, err
	}
	defer rows.Close()
	out := api.Administration{Boards: []api.ManagedBoard{}}
	for rows.Next() {
		var b api.ManagedBoard
		if err = rows.Scan(&b.ID, &b.Name, &b.Enabled, &b.Revision); err != nil {
			return api.Administration{}, err
		}
		out.Boards = append(out.Boards, b)
	}
	return out, rows.Err()
}

func (s *Store) UpdateBoard(ctx context.Context, id uuid.UUID, in api.EditBoard) (api.Reference, error) {
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE community.boards SET name=$2,enabled=$3,revision=revision+1
 WHERE id=$1 AND revision=$4 RETURNING id,revision`, id, in.Name, in.Enabled, in.ExpectedRevision).Scan(&ref.ID, &ref.Revision)
	var pg *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) || errors.As(err, &pg) && pg.Code == "23505" {
		return api.Reference{}, api.ErrConflict
	}
	return ref, err
}
