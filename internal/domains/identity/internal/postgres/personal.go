package postgres

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
)

// Lock policy before accounts, devices and grants. A close advances the epoch,
// so enabling access again cannot reactivate previously issued credentials.
func (s *Store) PersonalPolicy(ctx context.Context) (domain.PersonalPolicy, error) {
	var p domain.PersonalPolicy
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT id,epoch,revision,enabled,reads,searches,writes,concurrent_downloads,daily_bytes,changed_at
 FROM identity.personal_policy WHERE singleton FOR SHARE`).Scan(&p.ID, &p.Epoch, &p.Revision, &p.Enabled, &p.Reads, &p.Searches, &p.Writes, &p.Concurrent, &p.DailyBytes, &p.ChangedAt)
	return p, err
}

func (s *Store) UpdatePersonal(ctx context.Context, in api.PersonalUpdate) (api.RoleVersion, error) {
	var ref api.RoleVersion
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE identity.personal_policy SET enabled=$1,epoch=epoch+CASE WHEN enabled AND NOT $1 THEN 1 ELSE 0 END,
 reads=$2,searches=$3,writes=$4,concurrent_downloads=$5,daily_bytes=$6,revision=revision+1,changed_at=clock_timestamp()
 WHERE singleton AND revision=$7 RETURNING id,revision`, in.Enabled, in.Reads, in.Searches, in.Writes, in.Concurrent, in.DailyBytes, in.ExpectedRevision).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		err = api.ErrConflict
	}
	return ref, err
}

const activeKey = ` a.kind='user' AND a.enabled AND k.account_epoch=a.personal_epoch AND k.account_revision=a.revision
 AND k.revoked_at IS NULL AND k.expires_at>clock_timestamp() AND k.policy_epoch=$1 `

func (s *Store) PersonalStats(ctx context.Context, p domain.PersonalPolicy) (api.PersonalSettings, error) {
	settings := p.PersonalSettings
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT
 (SELECT count(*) FROM identity.personal_keys k JOIN identity.accounts a ON a.id=k.account_id WHERE `+activeKey+` AND $2),
 coalesce(sum(requests),0)::bigint,coalesce(sum(rejected),0)::bigint,coalesce(sum(bytes_used),0)::bigint
 FROM identity.personal_usage WHERE account_id=subject_id AND utc_day=(now() AT TIME ZONE 'UTC')::date`,
		p.Epoch, p.Enabled).Scan(&settings.ActiveDevices, &settings.Requests, &settings.Rejected, &settings.Bytes)
	return settings, err
}

// Credential lookup and revalidation share exactly the same predicates.
// Current requests hold share locks until the business transaction commits.
// Initial authentication alone takes a stronger device lock for last-use.
func (s *Store) PersonalActor(ctx context.Context, p domain.PersonalPolicy, id uuid.UUID, device bool, proof *domain.Proof, writeProfile bool) (api.Actor, error) {
	if !p.Enabled || id == uuid.Nil {
		return api.Actor{}, api.ErrUnauthenticated
	}
	selectKey := `SELECT a.id,a.revision,k.id,k.revision,`
	match := ` k.id=$2 AND ` + activeKey
	join := ` FROM identity.personal_keys k JOIN identity.accounts a ON a.id=k.account_id `
	lock := ` FOR SHARE OF a `
	if writeProfile {
		lock = ` FOR NO KEY UPDATE OF a `
	}
	if device {
		selectKey += `k.digest,k.allowed,k.expires_at,NULL::uuid,NULL::uuid`
	} else {
		selectKey += `t.digest,g.allowed,t.expires_at,g.client_id,g.id`
		join += `JOIN identity.personal_grants g ON g.device_id=k.id JOIN identity.personal_tokens t ON t.grant_id=g.id `
		match = ` t.id=$2 AND t.expires_at>clock_timestamp() AND g.revoked_at IS NULL AND g.key_revision=k.revision AND ` + activeKey
	}
	if proof != nil || device {
		lock += ` FOR NO KEY UPDATE OF k`
	} else {
		lock += ` FOR SHARE OF k`
	}
	if !device {
		lock += ` FOR SHARE OF g,t `
	}
	var digest []byte
	var grant, ref *uuid.UUID
	access := &api.PersonalAccess{}
	a := api.Actor{Kind: api.User, Personal: access}
	err := s.db.SQL(ctx).QueryRow(ctx, selectKey+join+" WHERE "+match+lock, p.Epoch, id).
		Scan(&a.ID, &a.Revision, &access.DeviceID, &access.KeyRevision, &digest, &access.Authorization, &access.ExpiresAt, &grant, &ref)
	if err != nil {
		return api.Actor{}, authError(err)
	}
	if proof != nil && (proof.Device != device || proof.ID != id || subtle.ConstantTimeCompare(proof.Digest[:], digest) != 1) {
		return api.Actor{}, api.ErrUnauthenticated
	}
	if !device {
		access.GrantID, access.GrantRef, access.TokenID = *grant, *ref, id
	}
	return a, nil
}

func iso(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func (s *Store) Devices(ctx context.Context, a api.Actor, p domain.PersonalPolicy) (api.Devices, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT k.id,k.revision,k.label,k.suffix,k.allowed,k.created_at,k.expires_at,k.rotated_at,
 k.last_used_at,k.last_operation,k.revoked_at,($3 AND `+activeKey+`) AS live
 FROM identity.personal_keys k JOIN identity.accounts a ON a.id=k.account_id
 WHERE k.account_id=$2 ORDER BY live DESC,k.created_at DESC,k.id DESC LIMIT 100`, p.Epoch, a.ID, p.Enabled)
	if err != nil {
		return api.Devices{}, err
	}
	defer rows.Close()
	list := api.Devices{Enabled: p.Enabled, Items: []api.Device{}}
	for rows.Next() {
		var d api.Device
		var rotated, last, revoked *time.Time
		if err = rows.Scan(&d.ID, &d.Revision, &d.Label, &d.Suffix, &d.Authorization, &d.CreatedAt, &d.ExpiresAt, &rotated, &last, &d.LastOperation, &revoked, &d.Active); err != nil {
			return api.Devices{}, err
		}
		d.RotatedAt, d.LastUsedAt, d.RevokedAt = iso(rotated), iso(last), iso(revoked)
		list.Items = append(list.Items, d)
	}
	return list, rows.Err()
}
