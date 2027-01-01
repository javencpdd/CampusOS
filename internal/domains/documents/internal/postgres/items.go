package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/documents/api"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type Store struct{ db *db.Database }

func New(d *db.Database) *Store { return &Store{db: d} }
func (s *Store) Create(ctx context.Context, owner uuid.UUID, h domain.Head) error {
	_, err := s.db.SQL(ctx).Exec(ctx, "INSERT INTO documents.items(id,owner_id,title,creator_grant) VALUES($1,$2,$3,nullif($4::uuid,$5))", h.ID, owner, h.Title, h.Creator, uuid.Nil)
	return err
}
func (s *Store) Lock(ctx context.Context, owner, id uuid.UUID, write bool) (domain.Head, error) {
	mode := " FOR SHARE"
	if write {
		mode = " FOR UPDATE"
	}
	var h domain.Head
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT id,revision,title,current_version,last_version,trashed,coalesce(creator_grant,$3)
 FROM documents.items WHERE id=$1 AND owner_id=$2`+mode, id, owner, uuid.Nil).Scan(&h.ID, &h.Revision, &h.Title, &h.Current, &h.Last, &h.Trashed, &h.Creator)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Head{}, api.ErrHidden
	}
	return h, err
}
func (s *Store) Update(ctx context.Context, h domain.Head) error {
	r, err := s.db.SQL(ctx).Exec(ctx, `UPDATE documents.items
 SET title=$2,current_version=$3,last_version=$4,trashed=$5,revision=$6,updated_at=clock_timestamp()
 WHERE id=$1 AND revision=$7`, h.ID, h.Title, h.Current, h.Last, h.Trashed, h.Revision, h.Revision-1)
	if err == nil && r.RowsAffected() != 1 {
		return api.ErrConflict
	}
	return err
}
func (s *Store) Delete(ctx context.Context, id uuid.UUID) error {
	r, err := s.db.SQL(ctx).Exec(ctx, "DELETE FROM documents.items WHERE id=$1 AND trashed", id)
	if err == nil && r.RowsAffected() != 1 {
		return api.ErrConflict
	}
	return err
}
func (s *Store) Page(ctx context.Context, owner uuid.UUID, trash bool, p paging.Position) ([]api.Summary, error) {
	return s.page(ctx, owner, trash, p, paging.Size+1, uuid.Nil, nil)
}
func (s *Store) PersonalPage(ctx context.Context, a identity.Actor, id uuid.UUID, p paging.Position, limit int) ([]api.Summary, error) {
	if a.Personal == nil {
		return nil, identity.ErrUnauthenticated
	}
	return s.page(ctx, a.ID, false, p, limit, id, a.Personal)
}
func (s *Store) page(ctx context.Context, owner uuid.UUID, trash bool, p paging.Position, limit int, id uuid.UUID, personal *identity.PersonalAccess) ([]api.Summary, error) {
	query := `SELECT i.id,i.revision,i.title,i.created_at,i.updated_at,
 v.number,v.name,v.media_type,v.size_bytes,v.created_at FROM documents.items i
 JOIN documents.versions v ON v.document_id=i.id AND v.number=i.current_version
 WHERE i.owner_id=$1 AND i.trashed=$2`
	args := []any{owner, trash, limit}
	if personal != nil {
		r := personal.Resources
		query += " AND ($4 OR i.id=ANY($5::uuid[]) OR ($6 AND i.creator_grant=$7))"
		args = append(args, r.Documents.All, r.Documents.IDs, r.CreateDocuments, personal.GrantRef)
		if id != uuid.Nil {
			query += " AND i.id=$8"
			args = append(args, id)
		} else if p.ID != uuid.Nil {
			query += " AND (i.created_at,i.id)<($8,$9)"
			args = append(args, p.Time, p.ID)
		}
	} else if p.ID != uuid.Nil {
		query += " AND (i.created_at,i.id)<($4,$5)"
		args = append(args, p.Time, p.ID)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, query+" ORDER BY i.created_at DESC,i.id DESC LIMIT $3", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]api.Summary, 0, limit)
	for rows.Next() {
		var m api.Summary
		v := &m.Current
		if err := rows.Scan(&m.ID, &m.Revision, &m.Title, &m.CreatedAt, &m.UpdatedAt, &v.Number, &v.Name, &v.MediaType, &v.Size, &v.CreatedAt); err != nil {
			return nil, err
		}
		m.CreatedAt = m.CreatedAt.UTC()
		m.UpdatedAt = m.UpdatedAt.UTC()
		v.CreatedAt = v.CreatedAt.UTC()
		result = append(result, m)
	}
	return result, rows.Err()
}
