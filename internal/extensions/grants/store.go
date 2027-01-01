// Package grants is the only writer of board-specific management approvals.
package grants

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/extensions/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Store struct {
	DB        *db.Database
	Directory identity.BoardDirectory
}

func (s Store) check(ctx context.Context, ids []uuid.UUID) error {
	if len(ids) < 1 || len(ids) > 32 {
		return api.ErrInvalid
	}
	sorted := slices.Clone(ids)
	slices.SortFunc(sorted, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	for i, id := range sorted {
		if id == uuid.Nil || (i > 0 && sorted[i-1] == id) {
			return api.ErrInvalid
		}
		enabled, err := s.Directory.BoardEnabled(ctx, id)
		if err != nil {
			return err
		}
		if !enabled {
			return api.ErrHidden
		}
	}
	return nil
}

func (s Store) Approve(ctx context.Context, i api.Installation, p api.Package, actor uuid.UUID, ids []uuid.UUID) error {
	if err := s.check(ctx, ids); err != nil {
		return err
	}
	_, err := s.DB.SQL(ctx).Exec(ctx, `INSERT INTO extensions.admin_approvals
 (installation_id,grant_epoch,package_id,digest,capability,approved_by,board_id)
 SELECT $1,$2,$3,$4,$5,$6,unnest($7::uuid[])`, i.ID, i.GrantEpoch, p.ID, p.Digest, p.Capability, actor, ids)
	return err
}

func (s Store) Activate(ctx context.Context, i api.Installation, p api.Package) error {
	if err := s.check(ctx, i.Boards); err != nil {
		return err
	}
	tag, err := s.DB.SQL(ctx).Exec(ctx, `UPDATE extensions.admin_approvals SET active=true
 WHERE installation_id=$1 AND grant_epoch=$2 AND package_id=$3 AND digest=$4 AND capability=$5 AND NOT active`,
		i.ID, i.GrantEpoch, p.ID, p.Digest, p.Capability)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.ConstraintName == "admin_active_capability" {
		return api.ErrOccupied
	}
	if err == nil && tag.RowsAffected() != int64(len(i.Boards)) {
		return api.ErrConflict
	}
	return err
}

func (s Store) Revoke(ctx context.Context, id uuid.UUID) error {
	_, err := s.DB.SQL(ctx).Exec(ctx, `UPDATE extensions.admin_approvals SET active=false WHERE installation_id=$1 AND active`, id)
	return err
}
