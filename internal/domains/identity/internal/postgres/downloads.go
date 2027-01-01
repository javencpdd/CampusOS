package postgres

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
)

// Both counters already exist after credential resolution. Serialize leases
// on the account counter before charging either subject. Rejecting admission
// still commits a denial, without charging bytes or holding a slot.
func (s *Store) BeginDownload(ctx context.Context, a api.Actor, p domain.PersonalPolicy, id uuid.UUID, size int64) (bool, error) {
	q := s.db.SQL(ctx)
	subjects := []uuid.UUID{a.ID, a.Personal.DeviceID}
	denied := false
	for _, subject := range subjects {
		var bytes int64
		err := q.QueryRow(ctx, `SELECT CASE WHEN utc_day=(now() AT TIME ZONE 'UTC')::date THEN bytes_used ELSE 0 END
 FROM identity.personal_usage WHERE account_id=$1 AND subject_id=$2 FOR UPDATE`, a.ID, subject).Scan(&bytes)
		if err != nil {
			return false, err
		}
		if size > p.DailyBytes-bytes {
			denied = true
		}
	}
	var count int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM identity.personal_downloads WHERE account_id=$1 AND expires_at>clock_timestamp()`, a.ID).Scan(&count); err != nil {
		return false, err
	}
	if denied || count >= p.Concurrent {
		_, err := q.Exec(ctx, `UPDATE identity.personal_usage SET rejected=rejected+1 WHERE account_id=$1 AND subject_id=ANY($2::uuid[])`, a.ID, subjects)
		return false, err
	}
	// A request admitted just before midnight must not consume yesterday's
	// counter. Charge the whole advertised length before streaming.
	if _, err := q.Exec(ctx, `UPDATE identity.personal_usage SET bytes_used=$3+CASE WHEN utc_day=(now() AT TIME ZONE 'UTC')::date THEN bytes_used ELSE 0 END,
 requests=CASE WHEN utc_day=(now() AT TIME ZONE 'UTC')::date THEN requests ELSE 0 END,
 rejected=CASE WHEN utc_day=(now() AT TIME ZONE 'UTC')::date THEN rejected ELSE 0 END,
 utc_day=(now() AT TIME ZONE 'UTC')::date WHERE account_id=$1 AND subject_id=ANY($2::uuid[])`, a.ID, subjects, size); err != nil {
		return false, err
	}
	_, err := q.Exec(ctx, `INSERT INTO identity.personal_downloads(id,account_id,device_id,expires_at) VALUES($1,$2,$3,$4)`, id, a.ID, a.Personal.DeviceID, a.Personal.ExpiresAt)
	return err == nil, err
}

func (s *Store) CheckDownload(ctx context.Context, a api.Actor, id uuid.UUID) error {
	var found bool
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT true FROM identity.personal_downloads WHERE id=$1 AND account_id=$2 AND device_id=$3 AND expires_at>clock_timestamp() FOR SHARE`, id, a.ID, a.Personal.DeviceID).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ErrUnauthenticated
	}
	return err
}
func (s *Store) EndDownload(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `DELETE FROM identity.personal_downloads WHERE id=$1`, id)
	return err
}
