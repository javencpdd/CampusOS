package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
)

func authError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ErrUnauthenticated
	}
	return err
}

func (s *Store) Credentials(ctx context.Context, kind api.Kind, login string) (api.Account, []byte, error) {
	var a api.Account
	var hash []byte
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT id,kind,revision,display_name,password_hash
 FROM identity.accounts WHERE kind=$1 AND login=$2 AND enabled`, kind, login).
		Scan(&a.ID, &a.Kind, &a.Revision, &a.DisplayName, &hash)
	return a, hash, authError(err)
}

func sessionFrom(row pgx.Row) (api.Session, error) {
	var state api.Session
	a := &state.Account
	if err := row.Scan(&a.ID, &a.Kind, &a.Revision, &a.DisplayName, &a.SessionID, &state.ExpiresAt); err != nil {
		return api.Session{}, authError(err)
	}
	state.ExpiresAt = state.ExpiresAt.UTC()
	return state, nil
}

// Do not hold a database connection while checking a password. Recheck
// the observed revision and enabled state under lock before issuing.
func (s *Store) Issue(ctx context.Context, a api.Actor, digest domain.Digest, lifetime time.Duration) (api.Session, error) {
	return sessionFrom(s.db.SQL(ctx).QueryRow(ctx, `WITH subject AS (
    SELECT id,kind,revision,display_name FROM identity.accounts
    WHERE id=$1 AND kind=$2 AND revision=$3 AND enabled FOR SHARE
 ), issued AS (
    INSERT INTO identity.sessions(digest,account_id,revision,expires_at)
    SELECT $4,id,revision,now()+$5*interval '1 second' FROM subject
    RETURNING id,expires_at
 )
 SELECT a.id,a.kind,a.revision,a.display_name,s.id,s.expires_at FROM subject a CROSS JOIN issued s`,
		a.ID, a.Kind, a.Revision, digest[:], int64(lifetime/time.Second)))
}

const activeSession = ` FROM identity.sessions s JOIN identity.accounts a ON s.account_id=a.id
 WHERE a.enabled AND s.revision=a.revision AND s.revoked_at IS NULL AND s.expires_at>statement_timestamp() `

func (s *Store) Resolve(ctx context.Context, kind api.Kind, digest domain.Digest) (api.Session, error) {
	return sessionFrom(s.db.SQL(ctx).QueryRow(ctx, `SELECT a.id,a.kind,a.revision,a.display_name,s.id,s.expires_at`+
		activeSession+"AND a.kind=$1 AND s.digest=$2", kind, digest[:]))
}

func (s *Store) Current(ctx context.Context, a api.Actor) error {
	// Within a write transaction the shared locks also order deactivation
	// and logout relative to the command. Outside it this is a point check.
	var ok bool
	return authError(s.db.SQL(ctx).QueryRow(ctx, "SELECT true"+activeSession+
		"AND a.kind=$1 AND a.id=$2 AND a.revision=$3 AND s.id=$4 FOR SHARE OF a,s",
		a.Kind, a.ID, a.Revision, a.SessionID).Scan(&ok))
}

func (s *Store) Revoke(ctx context.Context, kind api.Kind, digest domain.Digest) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `UPDATE identity.sessions s SET revoked_at=statement_timestamp()
  FROM identity.accounts a WHERE a.id=s.account_id AND a.kind=$1 AND s.digest=$2 AND s.revoked_at IS NULL`,
		kind, digest[:])
	return err
}
