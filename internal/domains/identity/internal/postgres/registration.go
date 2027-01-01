package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
)

func (s *Store) CreateRegistrationChallenge(ctx context.Context, proof domain.RegistrationChallenge) (time.Time, error) {
	q := s.db.SQL(ctx)
	// Serialize issuance against the rolling instance and address limits.
	if _, err := q.Exec(ctx, "SELECT pg_advisory_xact_lock(178260, 40)"); err != nil {
		return time.Time{}, err
	}
	var expires time.Time
	err := q.QueryRow(ctx, `INSERT INTO identity.registration_challenges(id,address_digest,token_digest)
    SELECT $1,$2,$3 WHERE NOT EXISTS (
      SELECT FROM identity.registration_challenges
      WHERE address_digest=$2 AND issued_at>statement_timestamp()-interval '1 minute')
    AND (SELECT count(*) FROM identity.registration_challenges
         WHERE address_digest=$2 AND issued_at>statement_timestamp()-interval '1 hour')<4
    AND (SELECT count(*) FROM identity.registration_challenges
         WHERE issued_at>statement_timestamp()-interval '1 hour')<120
    RETURNING expires_at`, proof.ID, proof.Address[:], proof.Token[:]).Scan(&expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, api.ErrLimited
	}
	if err != nil {
		return time.Time{}, err
	}
	_, err = q.Exec(ctx, `UPDATE identity.registration_challenges SET canceled_at=clock_timestamp()
    WHERE address_digest=$1 AND id<>$2 AND consumed_at IS NULL AND canceled_at IS NULL
    AND expires_at>statement_timestamp()`, proof.Address[:], proof.ID)
	return expires.UTC(), err
}

func (s *Store) RedeemRegistration(ctx context.Context, proof domain.RegistrationChallenge) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, `UPDATE identity.registration_challenges SET consumed_at=clock_timestamp()
    WHERE token_digest=$1 AND address_digest=$2 AND consumed_at IS NULL AND canceled_at IS NULL
    AND expires_at>clock_timestamp()`, proof.Token[:], proof.Address[:])
	if err == nil && tag.RowsAffected() != 1 {
		return api.ErrInvalid
	}
	return err
}

func (s *Store) RegistrationMailActive(ctx context.Context, id uuid.UUID) (bool, error) {
	var live bool
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT true FROM identity.registration_challenges WHERE id=$1
    AND consumed_at IS NULL AND canceled_at IS NULL AND expires_at>clock_timestamp() FOR SHARE`, id).Scan(&live)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return live, err
}

func (s *Store) ClearExpiredRegistration(ctx context.Context) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `DELETE FROM identity.registration_challenges WHERE id IN (
    SELECT id FROM identity.registration_challenges WHERE expires_at<statement_timestamp()-interval '24 hours'
    ORDER BY expires_at,id LIMIT 1000 FOR UPDATE SKIP LOCKED)`)
	return err
}
