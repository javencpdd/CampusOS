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

// Serialize device creation and mass revocation for this account. Do this
// before locking the caller's session, avoiding competing share-lock upgrades.
func (s *Store) LockPersonalAccount(ctx context.Context, id uuid.UUID) error {
	var ok bool
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT true FROM identity.accounts WHERE id=$1 AND kind='user' FOR NO KEY UPDATE`, id).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ErrPersonalMissing
	}
	return err
}
func (s *Store) InsertDevice(ctx context.Context, a api.Actor, p domain.PersonalPolicy, in api.IssueDevice, proof domain.Proof) (api.DeviceSecret, error) {
	var v api.DeviceSecret
	err := s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO identity.personal_keys(id,account_id,account_revision,account_epoch,policy_epoch,label,digest,suffix,allowed,expires_at)
 SELECT $3,a.id,a.revision,a.personal_epoch,$1,$4,$5,$6,$7,clock_timestamp()+$8*interval '24 hours'
 FROM identity.accounts a WHERE a.id=$2 AND enabled AND kind='user' AND revision=$9 AND
 (SELECT count(*) FROM identity.personal_keys k WHERE k.account_id=a.id AND `+activeKey+`)<10
 RETURNING id,revision,expires_at`, p.Epoch, a.ID, proof.ID, in.Label, proof.Digest[:], proof.ID.String()[30:], in.Authorization, in.Days, a.Revision).
		Scan(&v.ID, &v.Revision, &v.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = api.ErrPersonalLimit
	}
	return v, err
}

func (s *Store) RotateDevice(ctx context.Context, a api.Actor, p domain.PersonalPolicy, expected int64, proof domain.Proof) (api.DeviceSecret, error) {
	var v api.DeviceSecret
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE identity.personal_keys k SET digest=$4,revision=k.revision+1,rotated_at=clock_timestamp()
 FROM identity.accounts a WHERE a.id=k.account_id AND a.id=$2 AND k.id=$3 AND `+activeKey+` AND k.revision=$5
 RETURNING k.id,k.revision,k.expires_at`, p.Epoch, a.ID, proof.ID, proof.Digest[:], expected).Scan(&v.ID, &v.Revision, &v.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		err = s.db.SQL(ctx).QueryRow(ctx, `SELECT EXISTS(SELECT FROM identity.personal_keys WHERE account_id=$1 AND id=$2)`, a.ID, proof.ID).Scan(&exists)
		if err == nil {
			err = api.ErrPersonalMissing
			if exists {
				err = api.ErrConflict
			}
		}
	}
	return v, err
}

func (s *Store) RemoveDevice(ctx context.Context, owner, id uuid.UUID) (int64, error) {
	var revision int64
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE identity.personal_keys SET revoked_at=clock_timestamp(),revision=revision+1
 WHERE id=$1 AND account_id=$2 AND revoked_at IS NULL RETURNING revision`, id, owner).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		err = s.db.SQL(ctx).QueryRow(ctx, `SELECT EXISTS(SELECT FROM identity.personal_keys WHERE account_id=$1 AND id=$2)`, owner, id).Scan(&exists)
		if err == nil && !exists {
			err = api.ErrPersonalMissing
		}
	}
	return revision, err
}

func (s *Store) RevokePersonal(ctx context.Context, account uuid.UUID) (api.RoleVersion, error) {
	var ref api.RoleVersion
	q := s.db.SQL(ctx)
	if err := q.QueryRow(ctx, `UPDATE identity.accounts SET personal_epoch=personal_epoch+1
 WHERE id=$1 AND kind='user' RETURNING id,personal_epoch`, account).Scan(&ref.ID, &ref.Revision); err != nil {
		return ref, err
	}
	_, err := q.Exec(ctx, `UPDATE identity.personal_keys SET revoked_at=clock_timestamp(),revision=revision+1
 WHERE account_id=$1 AND revoked_at IS NULL`, account)
	return ref, err
}

// One client-supplied UUID permanently identifies an immutable authorization
// under one device. Neither rotation nor a retry may resurrect a revoked grant.
func (s *Store) MintToken(ctx context.Context, a api.Actor, in api.Exchange, proof domain.Proof) (time.Time, error) {
	q := s.db.SQL(ctx)
	current := a.Personal
	_, err := q.Exec(ctx, `INSERT INTO identity.personal_grants(device_id,client_id,key_revision,allowed)
 VALUES($1,$2,$3,$4) ON CONFLICT (device_id,client_id) DO NOTHING`, current.DeviceID, in.GrantID, current.KeyRevision, in.Authorization)
	if err != nil {
		return time.Time{}, err
	}
	var grant uuid.UUID
	err = q.QueryRow(ctx, `SELECT id FROM identity.personal_grants WHERE device_id=$1 AND client_id=$2 AND key_revision=$3
 AND revoked_at IS NULL AND allowed=$4::jsonb FOR UPDATE`, current.DeviceID, in.GrantID, current.KeyRevision, in.Authorization).Scan(&grant)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, api.ErrConflict
	}
	if err != nil {
		return time.Time{}, err
	}
	var expires time.Time
	err = q.QueryRow(ctx, `INSERT INTO identity.personal_tokens(id,grant_id,digest,expires_at)
 SELECT $1,$2,$3,least(clock_timestamp()+interval '5 minutes',$4::timestamptz)
 WHERE $4::timestamptz>clock_timestamp() AND (SELECT count(*) FROM identity.personal_tokens WHERE grant_id=$2 AND expires_at>clock_timestamp())<32
 RETURNING expires_at`, proof.ID, grant, proof.Digest[:], current.ExpiresAt).Scan(&expires)
	if errors.Is(err, pgx.ErrNoRows) {
		err = api.ErrPersonalLimit
	}
	return expires, err
}
func (s *Store) RemoveGrant(ctx context.Context, device, id uuid.UUID) (uuid.UUID, error) {
	var ref uuid.UUID
	err := s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO identity.personal_grants AS g(device_id,client_id,key_revision,allowed,revoked_at)
 SELECT id,$2,revision,'{}',clock_timestamp() FROM identity.personal_keys WHERE id=$1
 ON CONFLICT (device_id,client_id) DO UPDATE SET revoked_at=clock_timestamp()
 WHERE g.revoked_at IS NULL RETURNING id`, device, id).Scan(&ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	return ref, err
}

func (s *Store) ReserveVerification(ctx context.Context, id uuid.UUID) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, `INSERT INTO identity.personal_attempts AS v (account_id) VALUES ($1)
 ON CONFLICT(account_id) DO UPDATE SET
 started_at=CASE WHEN v.started_at<=excluded.started_at-interval '1 minute' THEN excluded.started_at ELSE v.started_at END,
 attempts=CASE WHEN v.started_at<=excluded.started_at-interval '1 minute' THEN 1 ELSE v.attempts+1 END
 WHERE v.attempts<20 OR v.started_at<=excluded.started_at-interval '1 minute'`, id)
	if err == nil && tag.RowsAffected() != 1 {
		return api.ErrPersonalLimit
	}
	return err
}
