package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
)

func (s *Store) RecoveryPassword(ctx context.Context, a api.Actor) ([]byte, error) {
	if a.Kind != api.User {
		return nil, api.ErrForbidden
	}
	return s.SessionPassword(ctx, a)
}
func (s *Store) SessionPassword(ctx context.Context, a api.Actor) ([]byte, error) {
	var hash []byte
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT password_hash FROM identity.accounts
   WHERE id=$1 AND revision=$2 AND kind=$3 AND enabled`, a.ID, a.Revision, a.Kind).Scan(&hash)
	return hash, authError(err)
}

func (s *Store) Contact(ctx context.Context, id uuid.UUID) (string, error) {
	var address string
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT address FROM identity.recovery_contacts WHERE account_id=$1 AND enabled`, id).Scan(&address)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return address, err
}

func (s *Store) RecoverySubject(ctx context.Context, login string) (api.Actor, error) {
	var a api.Actor
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT id,kind,revision FROM identity.accounts WHERE kind='user' AND login=$1 AND enabled`, login).Scan(&a.ID, &a.Kind, &a.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Actor{}, nil
	}
	return a, err
}

// All changes to the contact or password lock the account first. Public
// reset requests must use an already verified address from this locked row.
func (s *Store) LockMember(ctx context.Context, a api.Actor) error {
	var ready bool
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT true FROM identity.accounts WHERE id=$1 AND kind='user'
    AND revision=$2 AND enabled FOR UPDATE`, a.ID, a.Revision).Scan(&ready)
	return authError(err)
}

func (s *Store) ChangeContact(ctx context.Context, id uuid.UUID, address string) error {
	q := s.db.SQL(ctx)
	if address == "" {
		_, err := q.Exec(ctx, `DELETE FROM identity.recovery_contacts WHERE account_id=$1`, id)
		return err
	}
	_, err := q.Exec(ctx, `INSERT INTO identity.recovery_contacts(account_id,address) VALUES($1,$2)
    ON CONFLICT(account_id) DO UPDATE SET address=excluded.address,verified_at=clock_timestamp(),enabled=true`, id, address)
	var p *pgconn.PgError
	if errors.As(err, &p) && p.Code == "23505" {
		return api.ErrConflict
	}
	return err
}

func (s *Store) ReplacePassword(ctx context.Context, a api.Actor, hash []byte) error {
	q := s.db.SQL(ctx)
	tag, err := q.Exec(ctx, `UPDATE identity.accounts SET password_hash=$3,revision=revision+1
    WHERE id=$1 AND revision=$2 AND kind='user' AND enabled`, a.ID, a.Revision, string(hash))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return api.ErrInvalid
	}
	_, err = q.Exec(ctx, `UPDATE identity.sessions SET revoked_at=clock_timestamp() WHERE account_id=$1 AND revoked_at IS NULL`, a.ID)
	return err
}

func (s *Store) CreateChallenge(ctx context.Context, c domain.Challenge) (time.Time, error) {
	q := s.db.SQL(ctx)
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(encode($1::bytea,'hex'),3517))`, c.Address[:]); err != nil {
		return time.Time{}, err
	}
	var expires time.Time
	err := q.QueryRow(ctx, `INSERT INTO identity.challenges
    (id,account_id,account_revision,purpose,token_digest,address_digest)
    SELECT $1,$2,$3,$4,$5,$6 WHERE NOT EXISTS(
      SELECT FROM identity.challenges WHERE account_id=$2 AND purpose=$4 AND issued_at>clock_timestamp()-interval '1 minute')
    AND (SELECT count(*) FROM identity.challenges WHERE account_id=$2 AND purpose=$4 AND issued_at>clock_timestamp()-interval '1 hour')<4
    AND (SELECT count(*) FROM identity.challenges WHERE address_digest=$6 AND purpose=$4 AND issued_at>clock_timestamp()-interval '1 hour')<4
    RETURNING expires_at`, c.ID, c.Subject.ID, c.Subject.Revision, c.Purpose, c.Token[:], c.Address[:]).Scan(&expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, api.ErrLimited
	}
	return expires.UTC(), err
}

func (s *Store) CancelChallenges(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `UPDATE identity.challenges SET canceled_at=clock_timestamp()
    WHERE account_id=$1 AND consumed_at IS NULL AND canceled_at IS NULL`, id)
	return err
}

func (s *Store) Redeem(ctx context.Context, c domain.Challenge) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, `UPDATE identity.challenges SET consumed_at=clock_timestamp()
    WHERE account_id=$1 AND account_revision=$2 AND purpose=$3 AND token_digest=$4 AND address_digest=$5
    AND consumed_at IS NULL AND canceled_at IS NULL AND expires_at>clock_timestamp()`, c.Subject.ID, c.Subject.Revision, c.Purpose, c.Token[:], c.Address[:])
	if err == nil && tag.RowsAffected() != 1 {
		return api.ErrInvalid
	}
	return err
}

func (s *Store) ResetSubject(ctx context.Context, token domain.Digest) (api.Actor, error) {
	var a api.Actor
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT account_id,account_revision FROM identity.challenges
    WHERE token_digest=$1 AND purpose='reset' AND consumed_at IS NULL AND canceled_at IS NULL AND expires_at>clock_timestamp()`, token[:]).Scan(&a.ID, &a.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Actor{}, api.ErrInvalid
	}
	a.Kind = api.User
	return a, err
}

func (s *Store) MailActive(ctx context.Context, id uuid.UUID) (bool, error) {
	var live bool
	err := s.db.SQL(ctx).QueryRow(ctx, `WITH member AS MATERIALIZED (
    SELECT id,revision FROM identity.accounts WHERE enabled AND kind='user'
    AND id=(SELECT account_id FROM identity.challenges WHERE id=$1) FOR SHARE
    ) SELECT true FROM member a JOIN identity.challenges c ON c.account_id=a.id AND c.account_revision=a.revision
    WHERE c.id=$1 AND c.consumed_at IS NULL AND c.canceled_at IS NULL AND c.expires_at>clock_timestamp() FOR SHARE OF c`, id).Scan(&live)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return live, err
}

func (s *Store) ClearExpired(ctx context.Context) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `DELETE FROM identity.challenges WHERE id IN (
   SELECT id FROM identity.challenges WHERE expires_at<statement_timestamp()-interval '24 hours'
   ORDER BY expires_at,id LIMIT 1000 FOR UPDATE SKIP LOCKED)`)
	return err
}
