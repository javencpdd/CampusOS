package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Store struct{ db *db.Database }

func New(database *db.Database) *Store { return &Store{db: database} }

func (s *Store) InsertAccount(ctx context.Context, kind api.Kind, login, name, hash string) (api.Account, error) {
	var account api.Account
	err := s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO identity.accounts(kind,login,display_name,password_hash)
  VALUES($1,$2,$3,$4) RETURNING id,kind,revision,display_name`, kind, login, name, hash).
		Scan(&account.ID, &account.Kind, &account.Revision, &account.DisplayName)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return api.Account{}, api.ErrConflict
	}
	return account, err
}
