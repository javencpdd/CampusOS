package postgres

import (
	"context"
	"errors"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/sdk/theme"
)

// Join through both theme and edition ID. A public request cannot pin a
// historical release, a disabled style, or a style belonging to the console.
func (s *Store) Edition(ctx context.Context, id uuid.UUID, revision int64, public bool) (theme.Pack, error) {
	var p theme.Pack
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT e.document
 FROM appearance.themes t JOIN appearance.packages p ON p.theme_id=t.id
 JOIN appearance.releases r ON r.theme_id=t.id AND r.revision=$2
 JOIN appearance.editions e ON e.theme_id=t.id AND e.id=r.edition_id
 WHERE t.id=$1 AND (NOT $3 OR
  (t.revision=r.revision AND r.enabled AND NOT p.removed AND p.target IN ('web','personal-space')))`, id, revision, public).Scan(&p)
	if errors.Is(err, pgx.ErrNoRows) {
		return theme.Pack{}, api.ErrHidden
	}
	return p, err
}
func (s *Store) Console(ctx context.Context) (api.Selected, error) {
	out := api.Selected{Packs: []theme.Pack{}}
	var p theme.Pack
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT e.document
 FROM appearance.site s JOIN appearance.themes t ON t.id=s.admin_theme_id
 JOIN appearance.packages p ON p.theme_id=t.id AND p.target='admin' AND NOT p.removed
 JOIN appearance.releases r ON r.theme_id=t.id AND r.revision=t.revision AND r.enabled
 JOIN appearance.editions e ON e.id=r.edition_id AND e.theme_id=t.id`).Scan(&p)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err == nil {
		out.Packs = append(out.Packs, p)
	}
	return out, err
}
func (s *Store) History(ctx context.Context, id uuid.UUID, before int64) (api.History, error) {
	const pageSize = 25
	if before == 0 {
		before = 1 << 53
	}
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT r.revision,e.version,r.action,r.name,r.enabled,r.created_at
 FROM appearance.releases r JOIN appearance.editions e ON e.id=r.edition_id AND e.theme_id=r.theme_id
 WHERE r.theme_id=$1 AND r.revision<$2 ORDER BY r.revision DESC LIMIT $3`, id, before, pageSize+1)
	if err != nil {
		return api.History{}, err
	}
	defer rows.Close()
	out := api.History{Items: []api.Record{}}
	for rows.Next() {
		var v api.Record
		if err := rows.Scan(&v.Revision, &v.Version, &v.Action, &v.Name, &v.Enabled, &v.CreatedAt); err != nil {
			return api.History{}, err
		}
		if len(out.Items) == pageSize {
			out.Next = strconv.FormatInt(out.Items[pageSize-1].Revision, 10)
			break
		}
		out.Items = append(out.Items, v)
	}
	return out, rows.Err()
}
