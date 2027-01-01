package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/space/api"
	"github.com/campusos/CampusOS/internal/domains/space/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Store struct{ db *db.Database }

func New(d *db.Database) *Store { return &Store{db: d} }

const fields = `SELECT id,owner_id,revision,bio,members,
 COALESCE(theme_id,$2),COALESCE(binding_id,$2),COALESCE(object_id,$2),presentation FROM space.profiles `

func scan(row pgx.Row) (domain.Profile, error) {
	var p domain.Profile
	err := row.Scan(&p.ID, &p.Owner, &p.Revision, &p.Bio, &p.Members, &p.ThemeID, &p.BindingID, &p.ObjectID, &p.Presentation)
	return p, err
}
func (s *Store) Read(ctx context.Context, viewer, id uuid.UUID) (domain.Profile, error) {
	p, err := scan(s.db.SQL(ctx).QueryRow(ctx, fields+"WHERE id=$1 AND (members OR owner_id=$3) FOR SHARE", id, uuid.Nil, viewer))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Profile{}, api.ErrHidden
	}
	return p, err
}
func (s *Store) My(ctx context.Context, owner uuid.UUID, edit bool) (domain.Profile, error) {
	sql := s.db.SQL(ctx)
	mode := " FOR SHARE"
	if edit {
		// Also serialize two first writes for an account with no profile.
		if _, err := sql.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,178268))", owner.String()); err != nil {
			return domain.Profile{}, err
		}
		mode = " FOR UPDATE"
	}
	p, err := scan(sql.QueryRow(ctx, fields+"WHERE owner_id=$1"+mode, owner, uuid.Nil))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Profile{Owner: owner}, nil
	}
	return p, err
}
func (s *Store) Preference(ctx context.Context, owner uuid.UUID) (api.Preference, error) {
	var out api.Preference
	err := s.db.SQL(ctx).QueryRow(ctx, "SELECT COALESCE(theme_id::text,'') FROM space.profiles WHERE owner_id=$1", owner).Scan(&out.ThemeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Preference{}, nil
	}
	return out, err
}
func optional(id uuid.UUID) any {
	if id == uuid.Nil {
		return nil
	}
	return id
}
func (s *Store) Save(ctx context.Context, p domain.Profile) (api.Reference, error) {
	var out api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO space.profiles AS saved (owner_id,bio,members,theme_id,binding_id,object_id,presentation)
 VALUES($1,$2,$3,$4,$5,$6,$7)
 ON CONFLICT (owner_id) DO UPDATE SET bio=EXCLUDED.bio,members=EXCLUDED.members,theme_id=EXCLUDED.theme_id,
 binding_id=EXCLUDED.binding_id,object_id=EXCLUDED.object_id,presentation=EXCLUDED.presentation,revision=saved.revision+1,updated_at=clock_timestamp()
 WHERE saved.revision=$8 RETURNING id,revision`,
		p.Owner, p.Bio, p.Members, optional(p.ThemeID), optional(p.BindingID), optional(p.ObjectID), p.Presentation, p.Revision).Scan(&out.ID, &out.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, api.ErrConflict
	}
	return out, err
}
