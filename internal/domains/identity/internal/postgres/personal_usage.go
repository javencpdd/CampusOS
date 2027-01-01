package postgres

import (
	"context"
	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
)

// Serialize each member's counters before the per-device row. Windows use
// database UTC time, including the download budget shared by all plugins.
func (s *Store) ChargePersonal(ctx context.Context, p domain.PersonalPolicy, a api.Actor, operation, category string, forbidden bool) (bool, error) {
	q := s.db.SQL(ctx)
	exceeded := false
	for _, subject := range []uuid.UUID{a.ID, a.Personal.DeviceID} {
		var read, search, write int
		err := q.QueryRow(ctx, `INSERT INTO identity.personal_usage AS u
    (account_id,subject_id,utc_day,minute,reads,searches,writes,requests)
    VALUES ($1,$2,(now() AT TIME ZONE 'UTC')::date,statement_timestamp(),
     ($3::text='read')::int,($3::text='search')::int,($3::text='write')::int,1)
    ON CONFLICT(account_id,subject_id) DO UPDATE SET
     minute=CASE WHEN u.minute>excluded.minute-interval '1 minute' THEN u.minute ELSE excluded.minute END,utc_day=excluded.utc_day,
     reads=excluded.reads+CASE WHEN u.minute>excluded.minute-interval '1 minute' THEN least(u.reads,100000) ELSE 0 END,
     searches=excluded.searches+CASE WHEN u.minute>excluded.minute-interval '1 minute' THEN least(u.searches,100000) ELSE 0 END,
     writes=excluded.writes+CASE WHEN u.minute>excluded.minute-interval '1 minute' THEN least(u.writes,100000) ELSE 0 END,
     requests=1+CASE WHEN u.utc_day=excluded.utc_day THEN u.requests ELSE 0 END,
     rejected=CASE WHEN u.utc_day=excluded.utc_day THEN u.rejected ELSE 0 END,
     bytes_used=CASE WHEN u.utc_day=excluded.utc_day THEN u.bytes_used ELSE 0 END
    RETURNING reads,searches,writes`, a.ID, subject, category).Scan(&read, &search, &write)
		if err != nil {
			return false, err
		}
		switch category {
		case "read":
			exceeded = exceeded || read > p.Reads
		case "search":
			exceeded = exceeded || search > p.Searches
		case "write":
			exceeded = exceeded || write > p.Writes
		default:
			return false, api.ErrInvalid
		}
	}
	if a.Personal.Action == api.PersonalForget || a.Personal.Action == api.PersonalRevoke {
		exceeded = false
	}
	if exceeded || forbidden {
		_, err := q.Exec(ctx, `UPDATE identity.personal_usage SET rejected=rejected+1 WHERE account_id=$1 AND subject_id IN ($1,$2)`, a.ID, a.Personal.DeviceID)
		return exceeded, err
	}
	_, err := q.Exec(ctx, `UPDATE identity.personal_keys SET last_used_at=clock_timestamp(),last_operation=$1 WHERE id=$2`, operation, a.Personal.DeviceID)
	return false, err
}

func (s *Store) ExpirePersonal(ctx context.Context) error {
	q := s.db.SQL(ctx)
	if _, err := q.Exec(ctx, `DELETE FROM identity.personal_tokens WHERE id IN (
 SELECT id FROM identity.personal_tokens WHERE expires_at<=clock_timestamp() ORDER BY expires_at LIMIT 2000 FOR UPDATE SKIP LOCKED)`); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `DELETE FROM identity.personal_downloads WHERE expires_at<=clock_timestamp()`)
	return err
}
