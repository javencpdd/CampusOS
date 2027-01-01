package postgres

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s *Store) SaveIntent(ctx context.Context, id uuid.UUID, in domain.Intent) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `INSERT INTO assets.personal_uploads(object_id,grant_ref,purpose,target_id)
 VALUES($1,$2,$3,nullif($4::uuid,$5))`, id, in.Grant, in.Purpose, in.Target, uuid.Nil)
	return err
}
func (s *Store) Intent(ctx context.Context, id uuid.UUID) (domain.Intent, error) {
	var out domain.Intent
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT grant_ref,purpose,coalesce(target_id,$2),coalesce(bound_id,$2)
 FROM assets.personal_uploads WHERE object_id=$1`, id, uuid.Nil).Scan(&out.Grant, &out.Purpose, &out.Target, &out.Bound)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Intent{}, api.ErrNotFound
	}
	return out, err
}
func (s *Store) ClaimUpload(ctx context.Context, id, grant, target uuid.UUID) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, `UPDATE assets.personal_uploads SET bound_id=$3 WHERE object_id=$1 AND grant_ref=$2
 AND purpose='new-document' AND bound_id IS NULL`, id, grant, target)
	if err == nil && tag.RowsAffected() != 1 {
		return api.ErrConflict
	}
	return err
}

func (s *Store) PersonalFiles(ctx context.Context, a identity.Actor, id uuid.UUID, p paging.Position, limit int) ([]api.PersonalFile, error) {
	res := a.Personal.Resources
	query := `SELECT o.id,o.revision,o.name,o.media_type,o.size_bytes,o.created_at
 FROM assets.objects o WHERE o.owner_id=$1 AND o.state='ready' AND
 ($2 OR o.id=ANY($3::uuid[]) OR ($4 AND EXISTS (SELECT FROM assets.personal_uploads u
 WHERE u.object_id=o.id AND u.purpose='file' AND u.grant_ref=$5)))`
	args := []any{a.ID, res.Files.All, res.Files.IDs, res.CreateFiles, a.Personal.GrantRef, limit}
	if id != uuid.Nil {
		query += " AND o.id=$7"
		args = append(args, id)
	} else if p.ID != uuid.Nil {
		query += " AND (o.created_at,o.id)<($7,$8)"
		args = append(args, p.Time, p.ID)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, query+" ORDER BY o.created_at DESC,o.id DESC LIMIT $6 FOR SHARE OF o", args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.PersonalFile, error) {
		var f api.PersonalFile
		err := row.Scan(&f.ID, &f.Revision, &f.Name, &f.MediaType, &f.Size, &f.CreatedAt)
		f.CreatedAt = f.CreatedAt.UTC()
		return f, err
	})
}
