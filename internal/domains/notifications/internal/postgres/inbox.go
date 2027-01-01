package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/notifications/api"
	"github.com/campusos/CampusOS/internal/domains/notifications/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type Store struct{ db *db.Database }

func New(d *db.Database) *Store { return &Store{db: d} }

func (s *Store) Deliver(ctx context.Context, e contract.Envelope, kind string, recipients []uuid.UUID) error {
	if len(recipients) == 0 {
		return nil
	}
	if !s.db.InTransaction(ctx) {
		return errors.New("delivery requires event transaction")
	}
	_, err := s.db.SQL(ctx).Exec(ctx, `INSERT INTO notifications.inbox
 (recipient_id,event_id,kind,resource_id,resource_revision,occurred_at)
 SELECT r.id,$2,$3,$4,$5,$6 FROM unnest($1::uuid[]) AS r(id)
 LEFT JOIN notifications.preferences p ON p.recipient_id=r.id
 WHERE CASE $3::text WHEN 'like' THEN COALESCE(p.likes,true)
 WHEN 'aid' THEN COALESCE(p.aid,true)
 WHEN 'reply' THEN COALESCE(p.replies,true) ELSE true END
 ON CONFLICT(recipient_id,event_id) DO NOTHING`, recipients, e.EventID, kind, e.ResourceID, e.ResourceVersion, e.OccurredAt)
	return err
}

func (s *Store) List(ctx context.Context, viewer uuid.UUID, unread bool, p paging.Position) ([]domain.Notice, error) {
	sql := `SELECT id,kind,resource_id,resource_revision,occurred_at,read_at IS NOT NULL
 FROM notifications.inbox WHERE recipient_id=$1`
	args := []any{viewer, paging.Size + 1}
	if unread {
		sql += " AND read_at IS NULL"
	}
	if p.ID != uuid.Nil {
		sql += " AND (occurred_at,id)<($3,$4)"
		args = append(args, p.Time, p.ID)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, sql+" ORDER BY occurred_at DESC,id DESC LIMIT $2", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]domain.Notice, 0, paging.Size+1)
	for rows.Next() {
		var n domain.Notice
		if err = rows.Scan(&n.ID, &n.Kind, &n.ResourceID, &n.Revision, &n.OccurredAt, &n.Read); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (s *Store) Mark(ctx context.Context, viewer, id uuid.UUID) error {
	row, err := s.db.SQL(ctx).Exec(ctx, `UPDATE notifications.inbox SET read_at=COALESCE(read_at,clock_timestamp())
 WHERE id=$1 AND recipient_id=$2`, id, viewer)
	if err == nil && row.RowsAffected() == 0 {
		return api.ErrNotFound
	}
	return err
}

func (s *Store) Preferences(ctx context.Context, id uuid.UUID) (api.Preferences, error) {
	var out api.Preferences
	err := s.db.SQL(ctx).QueryRow(ctx, "SELECT replies,likes,aid,revision FROM notifications.preferences WHERE recipient_id=$1", id).Scan(&out.Replies, &out.Likes, &out.Aid, &out.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Preferences{Replies: true, Likes: true, Aid: true}, nil
	}
	return out, err
}

func (s *Store) Change(ctx context.Context, id uuid.UUID, in api.Update) (int64, error) {
	var version int64
	var err error
	if in.ExpectedRevision == 0 {
		err = s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO notifications.preferences(recipient_id,replies,likes,aid)
  VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING RETURNING revision`, id, in.Replies, in.Likes, in.Aid).Scan(&version)
	} else {
		err = s.db.SQL(ctx).QueryRow(ctx, `UPDATE notifications.preferences SET replies=$2,likes=$3,aid=$5,revision=revision+1,updated_at=clock_timestamp()
  WHERE recipient_id=$1 AND revision=$4 RETURNING revision`, id, in.Replies, in.Likes, in.ExpectedRevision, in.Aid).Scan(&version)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, api.ErrConflict
	}
	return version, err
}
