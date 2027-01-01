package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s *Store) EnqueueMail(ctx context.Context, v domain.Letter, expires time.Time) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `INSERT INTO connectors.mail_queue(id,relay_digest,sealed,expires_at) VALUES($1,$2,$3,$4)`,
		v.ID, v.Digest, v.Sealed, expires)
	return err
}

func (s *Store) NextMail(ctx context.Context) (domain.Letter, error) {
	var v domain.Letter
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT id,relay_digest,sealed,attempts,expires_at<=clock_timestamp()
   FROM connectors.mail_queue WHERE state IN ('queued','sending') AND available_at<=statement_timestamp()
   ORDER BY available_at,id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&v.ID, &v.Digest, &v.Sealed, &v.Attempts, &v.Expired)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Letter{}, events.ErrEmpty
	}
	return v, err
}
func (s *Store) StartMail(ctx context.Context, v domain.Letter) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, `UPDATE connectors.mail_queue SET state='sending',attempts=attempts+1,
  revision=revision+1,available_at=clock_timestamp()+$3*interval '1 millisecond'
  WHERE id=$1 AND attempts=$2 AND state IN ('queued','sending') AND available_at<=clock_timestamp() AND expires_at>clock_timestamp()`,
		v.ID, v.Attempts, lease.Milliseconds())
	if err == nil && tag.RowsAffected() != 1 {
		return events.ErrStale
	}
	return err
}

func (s *Store) EndMail(ctx context.Context, v domain.Letter, state string, delay time.Duration, held bool) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, `UPDATE connectors.mail_queue SET state=$3,revision=revision+1,
    sealed=CASE WHEN $3='queued' THEN sealed END,available_at=clock_timestamp()+$4*interval '1 millisecond'
    WHERE id=$1 AND attempts=$2 AND state IN ('queued','sending')
    AND (NOT $5 OR (state='sending' AND available_at>clock_timestamp()))`, v.ID, v.Attempts, state, delay.Milliseconds(), held)
	if err == nil && tag.RowsAffected() != 1 {
		return events.ErrStale
	}
	return err
}

func (s *Store) MailRecords(ctx context.Context, open bool, p paging.Position) ([]api.MailRecord, error) {
	query := `SELECT id,revision,state,attempts,created_at,resolution FROM connectors.mail_queue WHERE true`
	args := []any{paging.Size + 1}
	if open {
		query += ` AND state='unknown' AND resolution=''`
	}
	if p.ID != uuid.Nil {
		query += ` AND (created_at,id)<($2,$3)`
		args = append(args, p.Time, p.ID)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, query+` ORDER BY created_at DESC,id DESC LIMIT $1`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (api.MailRecord, error) {
		var v api.MailRecord
		err := r.Scan(&v.ID, &v.Revision, &v.State, &v.Attempts, &v.CreatedAt, &v.Resolution)
		return v, err
	})
}

func (s *Store) ReviewMail(ctx context.Context, id uuid.UUID, in api.Review) (api.Reference, error) {
	return change(s.db.SQL(ctx).QueryRow(ctx, `UPDATE connectors.mail_queue SET resolution=$3,revision=revision+1,reviewed_at=clock_timestamp()
    WHERE id=$1 AND revision=$2 AND state='unknown' AND resolution='' RETURNING id,revision`, id, in.ExpectedRevision, in.Resolution))
}
