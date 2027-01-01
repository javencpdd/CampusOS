package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

func (s *Store) Bindings(ctx context.Context) (api.Bindings, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT b.id,b.revision,b.board_id,a.login,a.display_name,b.role,b.active
 FROM identity.role_bindings b JOIN identity.accounts a ON a.id=b.account_id
 WHERE b.board_id IS NOT NULL ORDER BY b.active DESC,b.role,a.login,b.board_id`)
	if err != nil {
		return api.Bindings{}, err
	}
	defer rows.Close()
	out := api.Bindings{Items: []api.Binding{}}
	for rows.Next() {
		var b api.Binding
		if err = rows.Scan(&b.ID, &b.Revision, &b.BoardID, &b.Login, &b.DisplayName, &b.Role, &b.Active); err != nil {
			return api.Bindings{}, err
		}
		out.Items = append(out.Items, b)
	}
	return out, rows.Err()
}

func (s *Store) SetRole(ctx context.Context, owner uuid.UUID, in api.RoleChange, kind api.Kind) (api.RoleVersion, error) {
	q := s.db.SQL(ctx)
	var target uuid.UUID
	// Allow removal even if the target account has since been disabled.
	err := q.QueryRow(ctx, `SELECT id FROM identity.accounts WHERE kind=$1 AND login=$2 AND (enabled OR NOT $3)
 AND id<>$4 FOR SHARE`, kind, in.Login, in.Active, owner).Scan(&target)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.RoleVersion{}, api.ErrUnavailableTarget
	}
	if err != nil {
		return api.RoleVersion{}, err
	}
	var ref api.RoleVersion
	if in.ExpectedRevision == 0 {
		err = q.QueryRow(ctx, `INSERT INTO identity.role_bindings(account_id,role,board_id,changed_by)
  VALUES($1,$2,$3,$4) ON CONFLICT(account_id,role,board_id) DO NOTHING RETURNING id,revision`, target, in.Role, in.BoardID, owner).Scan(&ref.ID, &ref.Revision)
	} else {
		err = q.QueryRow(ctx, `UPDATE identity.role_bindings SET active=$5,changed_by=$4,changed_at=clock_timestamp(),revision=revision+1
  WHERE account_id=$1 AND role=$2 AND board_id=$3 AND revision=$6 AND active<>$5 RETURNING id,revision`,
			target, in.Role, in.BoardID, owner, in.Active, in.ExpectedRevision).Scan(&ref.ID, &ref.Revision)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return api.RoleVersion{}, api.ErrConflict
	}
	return ref, err
}
