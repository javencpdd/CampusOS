package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

// Read after acquiring the lock so a second installer sees the first commit.
// Disabled administrators still count. Initialization is never a reset path.
func (s *Store) LockBootstrap(ctx context.Context) error {
	sql := s.db.SQL(ctx)
	if _, err := sql.Exec(ctx, "SELECT pg_advisory_xact_lock(178260,2)"); err != nil {
		return err
	}
	var exists bool
	if err := sql.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM identity.accounts WHERE kind='admin')").Scan(&exists); err != nil {
		return err
	}
	if exists {
		return api.ErrConflict
	}
	return nil
}

func (s *Store) GrantOwner(ctx context.Context, account uuid.UUID) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, `INSERT INTO identity.role_bindings(account_id,role,changed_by)
 SELECT id,'owner',id FROM identity.accounts WHERE id=$1 AND kind='admin' AND enabled`, account)
	if err == nil && tag.RowsAffected() != 1 {
		return api.ErrForbidden
	}
	return err
}

func (s *Store) Scope(ctx context.Context, account uuid.UUID, kind api.Kind) (api.Scope, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT role,board_id FROM identity.role_bindings
 WHERE account_id=$1 AND active AND (($2='admin' AND role IN ('owner','reviewer')) OR ($2='user' AND role='moderator'))
 ORDER BY board_id`, account, string(kind))
	if err != nil {
		return api.Scope{}, err
	}
	defer rows.Close()
	out := api.Scope{Boards: []uuid.UUID{}}
	for rows.Next() {
		var role api.Role
		var board *uuid.UUID
		if err = rows.Scan(&role, &board); err != nil {
			return api.Scope{}, err
		}
		if role == api.Owner {
			out.Owner = true
		} else if board != nil {
			out.Boards = append(out.Boards, *board)
		}
	}
	return out, rows.Err()
}

// Use the same row lock for a decision and for revoking a scope. A waiting
// reader sees the committed active state under READ COMMITTED.
func (s *Store) LockGrant(ctx context.Context, a api.Actor, board uuid.UUID) error {
	var ok bool
	var target *uuid.UUID
	if board != uuid.Nil {
		target = &board
	}
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT true FROM identity.role_bindings
 WHERE account_id=$1 AND active AND (
    ($2='admin' AND role='owner') OR
    (board_id=$3 AND (($2='admin' AND role='reviewer') OR ($2='user' AND role='moderator')))
 ) ORDER BY role LIMIT 1 FOR SHARE`, a.ID, string(a.Kind), target).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ErrForbidden
	}
	return err
}
