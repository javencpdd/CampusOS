package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Store struct{ db *db.Database }

func New(d *db.Database) *Store { return &Store{db: d} }

// Read site and current releases from one snapshot. Public output omits
// disabled themes, including a disabled site selection. Explicitly limit the
// singleton side: before ANALYZE a cross join to a fresh site table otherwise
// inflates row estimates enough to compile a JIT plan for a tiny directory.
func (s *Store) Catalog(ctx context.Context, admin bool) (api.Catalog, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT s.brand,COALESCE(s.theme_id::text,''),s.revision,
 CASE WHEN $1 THEN COALESCE(s.admin_theme_id::text,'') ELSE '' END,COALESCE(s.space_theme_id::text,''),
 COALESCE(r.theme_id,'00000000-0000-0000-0000-000000000000'),COALESCE(r.revision,0),
 COALESCE(r.name,''),COALESCE(r.accent,''),COALESCE(r.corners,''),COALESCE(r.enabled,false),
 COALESCE(p.target,''),COALESCE(p.slug,''),COALESCE(p.removed,false),COALESCE(e.version,''),COALESCE(e.author,''),
 CASE WHEN $1 AND p.theme_id IS NOT NULL THEN COALESCE((SELECT version FROM appearance.editions newer
 WHERE newer.theme_id=p.theme_id ORDER BY version_code DESC LIMIT 1),'') ELSE '' END
 FROM (SELECT * FROM appearance.site WHERE singleton LIMIT 1) s LEFT JOIN (
 appearance.themes t JOIN appearance.releases r ON r.theme_id=t.id AND r.revision=t.revision
 LEFT JOIN appearance.packages p ON p.theme_id=t.id
 LEFT JOIN appearance.editions e ON e.id=r.edition_id AND e.theme_id=t.id)
 ON ($1 OR (r.enabled AND (p.theme_id IS NULL OR (NOT p.removed AND p.target<>'admin' AND e.id IS NOT NULL))))
 ORDER BY r.name,r.theme_id`, admin)
	if err != nil {
		return api.Catalog{}, err
	}
	defer rows.Close()
	out := api.Catalog{Themes: []api.Theme{}}
	found, spaceFound := false, false
	for rows.Next() {
		var t api.Theme
		if err := rows.Scan(&out.Brand, &out.ThemeID, &out.Revision, &out.AdminThemeID, &out.SpaceThemeID, &t.ID, &t.Revision, &t.Name, &t.Accent, &t.Corners, &t.Enabled, &t.Target, &t.Slug, &t.Removed, &t.Version, &t.Author, &t.Latest); err != nil {
			return api.Catalog{}, err
		}
		if t.ID != uuid.Nil {
			out.Themes = append(out.Themes, t)
			if out.SpaceThemeID == t.ID.String() {
				spaceFound = true
			}
			if out.ThemeID == t.ID.String() {
				found = true
			}
		}
	}
	if err := rows.Err(); err != nil {
		return api.Catalog{}, err
	}
	if out.Revision == 0 {
		return api.Catalog{}, errors.New("site settings unavailable")
	}
	if !spaceFound {
		out.SpaceThemeID = ""
	}
	if !found {
		out.ThemeID = ""
	}
	return out, nil
}
func (s *Store) RequireActive(ctx context.Context, id uuid.UUID) error {
	return s.RequireTarget(ctx, id, "web")
}
func (s *Store) Configure(ctx context.Context, in api.Settings) (api.Reference, error) {
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE appearance.site SET brand=$1,theme_id=nullif($2,'')::uuid,revision=revision+1
 WHERE revision=$3 RETURNING id,revision`, in.Brand, in.ThemeID, in.ExpectedRevision).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, api.ErrConflict
	}
	return ref, err
}
func (s *Store) Publish(ctx context.Context, id uuid.UUID, in api.Publish) (api.Reference, error) {
	sql := s.db.SQL(ctx)
	if id == uuid.Nil {
		id = uuid.New()
		if _, err := sql.Exec(ctx, "INSERT INTO appearance.themes (id,revision) VALUES($1,1)", id); err != nil {
			return api.Reference{}, err
		}
	} else {
		tag, err := sql.Exec(ctx, "UPDATE appearance.themes SET revision=revision+1 WHERE id=$1 AND revision=$2 AND NOT EXISTS(SELECT 1 FROM appearance.packages WHERE theme_id=$1)", id, in.ExpectedRevision)
		if err != nil {
			return api.Reference{}, err
		}
		if tag.RowsAffected() != 1 {
			return api.Reference{}, api.ErrConflict
		}
	}
	revision := in.ExpectedRevision + 1
	_, err := sql.Exec(ctx, `INSERT INTO appearance.releases(theme_id,revision,name,accent,corners,enabled) VALUES ($1,$2,$3,$4,$5,$6)`,
		id, revision, in.Name, in.Accent, in.Corners, in.Enabled)
	return api.Reference{ID: id, Revision: revision}, err
}
