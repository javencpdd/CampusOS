package postgres

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/sdk/theme"
)

func (s *Store) Change(ctx context.Context, id uuid.UUID, in api.Change) (api.Reference, error) {
	p, err := s.lockPackage(ctx, id, in.ExpectedRevision)
	if err != nil {
		return api.Reference{}, err
	}
	if p.removed != (in.Action == "restore") {
		return api.Reference{}, api.ErrConflict
	}
	sql := s.db.SQL(ctx)
	enabled := true
	switch in.Action {
	case "remove", "restore":
		if in.Action == "remove" {
			var selected bool
			if err := sql.QueryRow(ctx, `SELECT COALESCE($1 IN (theme_id,admin_theme_id,space_theme_id),false)
   FROM appearance.site FOR SHARE`, id).Scan(&selected); err != nil {
				return api.Reference{}, err
			}
			if selected {
				return api.Reference{}, api.ErrConflict
			}
			enabled = false
		} else if err := s.reserve(ctx); err != nil {
			return api.Reference{}, err
		}
		if _, err := sql.Exec(ctx, "UPDATE appearance.packages SET removed=$2 WHERE theme_id=$1", id, !enabled); err != nil {
			return api.Reference{}, err
		}
	case "enable", "disable":
		enabled = in.Action == "enable"
		if p.enabled == enabled {
			return api.Reference{}, api.ErrConflict
		}
	case "rollback":
		var prior uuid.UUID
		err := sql.QueryRow(ctx, `SELECT edition_id FROM appearance.releases
   WHERE theme_id=$1 AND revision=$2 AND action IN ('install','update','rollback')`, id, in.Revision).Scan(&prior)
		if errors.Is(err, pgx.ErrNoRows) {
			return api.Reference{}, api.ErrHidden
		}
		if err != nil {
			return api.Reference{}, err
		}
		if prior == p.edition {
			return api.Reference{}, api.ErrConflict
		}
		p.edition = prior
	default:
		return api.Reference{}, api.ErrInvalid
	}
	return s.appendRelease(ctx, id, in.ExpectedRevision, p.edition, in.Action, enabled)
}

func (s *Store) RequireTarget(ctx context.Context, id uuid.UUID, target string) error {
	var active bool
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT r.enabled AND NOT COALESCE(p.removed,false)
  FROM appearance.themes t JOIN appearance.releases r ON r.theme_id=t.id AND r.revision=t.revision
  LEFT JOIN appearance.packages p ON p.theme_id=t.id
  WHERE t.id=$1 AND COALESCE(p.target,'web')=$2 FOR SHARE OF t`, id, target).Scan(&active)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !active {
		return api.ErrHidden
	}
	return err
}

func (s *Store) Select(ctx context.Context, id uuid.UUID, in api.Select) (api.Reference, error) {
	field := map[string]string{theme.Web: "theme_id", theme.Admin: "admin_theme_id", theme.Space: "space_theme_id"}[in.Target]
	if field == "" {
		return api.Reference{}, api.ErrInvalid
	}
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE appearance.site SET `+field+`=NULLIF($1::uuid,$2::uuid),revision=revision+1
  WHERE revision=$3 RETURNING id,revision`, id, uuid.Nil, in.ExpectedRevision).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, api.ErrConflict
	}
	return ref, err
}
