package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/secondhand/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Store struct{ db *db.Database }

func New(d *db.Database) *Store { return &Store{db: d} }

func (s *Store) Insert(ctx context.Context, id uuid.UUID, in api.Publish) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `INSERT INTO secondhand.listings(thread_id,price_fen,condition,method,location,state)
 VALUES($1,$2,$3,$4,$5,'available')`, id, in.PriceFen, in.Condition, in.Method, in.Location)
	return err
}
func (s *Store) Find(ctx context.Context, id uuid.UUID) (api.Listing, error) {
	var out api.Listing
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT thread_id,price_fen,condition,method,location,state,revision,changed_at
 FROM secondhand.listings WHERE thread_id=$1`, id).Scan(&out.ID, &out.PriceFen, &out.Condition, &out.Method, &out.Location, &out.State, &out.Revision, &out.ChangedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Listing{}, forum.ErrNotFound
	}
	out.ChangedAt = out.ChangedAt.UTC()
	return out, err
}
func (s *Store) Save(ctx context.Context, id uuid.UUID, expected int64, state string) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, `UPDATE secondhand.listings SET state=$2,
 revision=revision+1,changed_at=clock_timestamp() WHERE thread_id=$1 AND revision=$3`, id, state, expected)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return forum.ErrConflict
	}
	return nil
}
