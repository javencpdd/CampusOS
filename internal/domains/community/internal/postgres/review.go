package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

func (s *Store) Subject(ctx context.Context, kind string, id uuid.UUID, write bool) (api.Evidence, error) {
	if kind == "reply" {
		return s.replySubject(ctx, id, write)
	}
	if kind != "thread" {
		return api.Evidence{}, api.ErrNotFound
	}
	var e api.Evidence
	e.Kind = kind
	// All complainants and reviewers lock the content before mutating its
	// case. A withdrawal cannot slip between a new report and case creation.
	lock := " FOR SHARE OF t"
	if write {
		lock = " FOR UPDATE OF t"
	}
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT t.id,t.revision,t.board_id,t.author_id,t.status='published',t.title,t.body,t.kind
 FROM community.threads t JOIN community.boards b ON b.id=t.board_id
 WHERE t.id=$1 AND t.visibility='members' AND b.enabled FOR SHARE OF b`+lock, id).
		Scan(&e.ID, &e.Revision, &e.BoardID, &e.AuthorID, &e.Published, &e.Title, &e.Body, &e.ContentKind)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Evidence{}, api.ErrNotFound
	}
	return e, err
}

func (s *Store) SetPublication(ctx context.Context, e api.Evidence, publish bool) (api.Reference, error) {
	if e.Kind != "thread" && e.Kind != "reply" {
		return api.Reference{}, api.ErrNotFound
	}
	old, next := "published", "withdrawn"
	if publish {
		old, next = next, old
	}
	if e.Kind == "reply" {
		return s.setReplyPublication(ctx, e, old, next)
	}
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE community.threads SET status=$6,revision=revision+1,updated_at=clock_timestamp()
 WHERE id=$1 AND board_id=$2 AND author_id=$3 AND revision=$4 AND status=$5 AND visibility='members'
 RETURNING id,revision`, e.ID, e.BoardID, e.AuthorID, e.Revision, old, next).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, api.ErrConflict
	}
	return ref, err
}
