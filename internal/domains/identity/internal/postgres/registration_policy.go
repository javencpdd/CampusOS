package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

// Registration writes and dispatch lock the policy before the challenge.
// A concurrent owner change then either precedes the check or waits for commit.
func (s *Store) RegistrationPolicy(ctx context.Context) (api.RegistrationSettings, error) {
	var p api.RegistrationSettings
	query := "SELECT mode,revision,changed_at FROM identity.registration_policy WHERE singleton"
	if s.db.InTransaction(ctx) {
		query += " FOR SHARE"
	}
	err := s.db.SQL(ctx).QueryRow(ctx, query).Scan(&p.Mode, &p.Revision, &p.ChangedAt)
	return p, err
}

func (s *Store) UpdateRegistration(ctx context.Context, in api.RegistrationUpdate) (api.RoleVersion, error) {
	var ref api.RoleVersion
	q := s.db.SQL(ctx)
	err := q.QueryRow(ctx, `UPDATE identity.registration_policy
 SET mode=$1,revision=revision+1,changed_at=clock_timestamp()
 WHERE singleton AND revision=$2 AND mode<>$1 RETURNING id,revision`,
		in.Mode, in.ExpectedRevision).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return ref, api.ErrConflict
	}
	if err != nil {
		return ref, err
	}
	// Switching back to email later must not resurrect earlier codes.
	_, err = q.Exec(ctx, `UPDATE identity.registration_challenges SET canceled_at=clock_timestamp()
 WHERE consumed_at IS NULL AND canceled_at IS NULL AND expires_at>statement_timestamp()`)
	return ref, err
}
