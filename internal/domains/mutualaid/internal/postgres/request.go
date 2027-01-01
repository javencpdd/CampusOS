package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/mutualaid/api"
	"github.com/campusos/CampusOS/internal/domains/mutualaid/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Store struct{ db *db.Database }

func New(d *db.Database) *Store { return &Store{db: d} }

func (s *Store) Insert(ctx context.Context, id uuid.UUID, in api.Open) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `INSERT INTO mutualaid.requests(thread_id,category,location,state)
 VALUES($1,$2,$3,'open')`, id, in.Category, in.Location)
	return err
}

func (s *Store) Find(ctx context.Context, id uuid.UUID) (domain.Record, error) {
	var r domain.Record
	var who *uuid.UUID
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT thread_id,category,location,state,participant_id,revision,changed_at
 FROM mutualaid.requests WHERE thread_id=$1`, id).Scan(&r.ID, &r.Category, &r.Location, &r.State, &who, &r.Revision, &r.ChangedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Record{}, forum.ErrNotFound
	}
	if who != nil {
		r.Participant = *who
	}
	return r, err
}

func (s *Store) Save(ctx context.Context, r domain.Record, recipient uuid.UUID, threadRevision int64) error {
	var who *uuid.UUID
	if r.Participant != uuid.Nil {
		who = &r.Participant
	}
	var notify *uuid.UUID
	var at *int64
	if recipient != uuid.Nil {
		notify = &recipient
		at = &threadRevision
	}
	tag, err := s.db.SQL(ctx).Exec(ctx, `UPDATE mutualaid.requests SET state=$2,participant_id=$3,
 notify_user_id=$5,notify_thread_revision=$6,
 revision=revision+1,changed_at=clock_timestamp() WHERE thread_id=$1 AND revision=$4`, r.ID, r.State, who, r.Revision-1, notify, at)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return forum.ErrConflict
	}
	return nil
}

func (s *Store) UpdateTargets(ctx context.Context, keys []forum.NoticeKey) (map[forum.NoticeKey]api.Target, error) {
	out := make(map[forum.NoticeKey]api.Target)
	var ids []uuid.UUID
	var versions []int64
	for _, key := range keys {
		if key.Kind == "aid" {
			ids = append(ids, key.ResourceID)
			versions = append(versions, key.Revision)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT r.thread_id,r.revision,r.state,r.notify_user_id,r.notify_thread_revision
 FROM unnest($1::uuid[],$2::bigint[]) AS k(id,revision)
 JOIN mutualaid.requests r ON r.thread_id=k.id AND r.revision=k.revision
 WHERE r.notify_user_id IS NOT NULL AND r.state IN ('open','in_progress','resolved')`, ids, versions)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		key := forum.NoticeKey{Kind: "aid"}
		var target api.Target
		if err := rows.Scan(&key.ResourceID, &key.Revision, &target.State, &target.RecipientID, &target.ThreadRevision); err != nil {
			return nil, err
		}
		out[key] = target
	}
	return out, rows.Err()
}
