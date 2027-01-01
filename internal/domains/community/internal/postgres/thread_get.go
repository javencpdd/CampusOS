package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
)

// Filter before returning any text from the database. Unavailable and
// absent posts deliberately have identical results for the reader.
const visibleThread = `b.enabled AND t.status='published'
 AND (t.visibility='members' OR (t.visibility='owner' AND t.author_id=$2))`

func (s *Store) ReadThread(ctx context.Context, id, viewer uuid.UUID) (domain.Record, error) {
	var r domain.Record
	p := &r.Post
	lock := ""
	if s.db.InTransaction(ctx) {
		lock = " FOR SHARE OF b,t"
	}
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT t.id,t.revision,t.kind,t.archived,t.title,t.body,t.created_at,t.updated_at,
 b.id,b.name,t.author_id,t.visibility,t.status,b.enabled,`+tagsSQL+`
 FROM community.threads t JOIN community.boards b ON b.id=t.board_id
 WHERE t.id=$1 AND `+visibleThread+lock, id, viewer).Scan(
		&p.ID, &p.Revision, &p.Kind, &p.Archived, &p.Title, &p.Body, &p.CreatedAt, &p.UpdatedAt, &p.Board.ID, &p.Board.Name,
		&r.AuthorID, &r.Visibility, &r.Status, &r.BoardEnabled, &p.Tags)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Record{}, api.ErrNotFound
	}
	if err != nil {
		return domain.Record{}, err
	}
	p.CreatedAt, p.UpdatedAt = p.CreatedAt.UTC(), p.UpdatedAt.UTC()
	return r, nil
}
