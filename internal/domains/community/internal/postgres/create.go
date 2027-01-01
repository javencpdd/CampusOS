package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Store struct{ db *db.Database }

func New(database *db.Database) *Store { return &Store{db: database} }

func (s *Store) InsertBoard(ctx context.Context, name string) (api.Board, error) {
	var board api.Board
	err := s.db.SQL(ctx).QueryRow(ctx, "INSERT INTO community.boards(name) VALUES($1) ON CONFLICT(name) DO NOTHING RETURNING id,name", name).Scan(&board.ID, &board.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Board{}, api.ErrConflict
	}
	return board, err
}

func (s *Store) InsertThread(ctx context.Context, author uuid.UUID, in api.NewThread) (api.Reference, error) {
	return s.InsertProjection(ctx, author, "post", in)
}

func (s *Store) InsertProjection(ctx context.Context, author uuid.UUID, kind string, in api.NewThread) (api.Reference, error) {
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO community.threads(board_id,author_id,title,body,visibility,kind)
  SELECT id,$2,$3,$4,$5,$6 FROM community.boards WHERE id=$1 AND enabled FOR SHARE
  RETURNING id,revision`, in.BoardID, author, in.Title, in.Body, in.Visibility, kind).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, api.ErrNotFound
	}
	return ref, err
}

func (s *Store) CheckBoard(ctx context.Context, id uuid.UUID) error {
	var ok bool
	err := s.db.SQL(ctx).QueryRow(ctx, "SELECT true FROM community.boards WHERE id=$1 AND enabled FOR SHARE", id).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ErrNotFound
	}
	return err
}
