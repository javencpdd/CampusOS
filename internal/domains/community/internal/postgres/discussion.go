package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

// Hold a share lock for the enclosing command. No content text is selected.
// A hidden reply or a hidden parent has the same result as a missing ID.
func (s *Store) InteractionTarget(ctx context.Context, kind string, id uuid.UUID) (api.Evidence, error) {
	e := api.Evidence{Kind: kind, Published: true}
	const member = ` t.status='published' AND t.visibility='members' AND b.enabled `
	sql := `SELECT t.id,t.board_id,t.author_id,t.revision FROM community.threads t
 JOIN community.boards b ON b.id=t.board_id WHERE t.id=$1 AND` + member + " FOR SHARE OF b,t"
	if kind == "reply" {
		sql = `SELECT r.id,t.board_id,r.author_id,r.revision FROM community.replies r
 JOIN community.threads t ON t.id=r.thread_id JOIN community.boards b ON b.id=t.board_id
 WHERE r.id=$1 AND r.status='published' AND` + member + " FOR SHARE OF b,t,r"
	} else if kind != "thread" {
		return api.Evidence{}, api.ErrInvalid
	}
	err := s.db.SQL(ctx).QueryRow(ctx, sql, id).Scan(&e.ID, &e.BoardID, &e.AuthorID, &e.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Evidence{}, api.ErrNotFound
	}
	return e, err
}
func (s *Store) InsertReply(ctx context.Context, author, thread uuid.UUID, body string) (api.Reference, error) {
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO community.replies(thread_id,author_id,body)
 VALUES($1,$2,$3) RETURNING id,revision`, thread, author, body).Scan(&ref.ID, &ref.Revision)
	return ref, err
}
func (s *Store) SetLike(ctx context.Context, actor uuid.UUID, in api.LikeInput) (api.Reference, error) {
	q := s.db.SQL(ctx)
	var ref api.Reference
	var err error
	var thread, reply *uuid.UUID
	if in.TargetKind == "reply" {
		reply = &in.TargetID
	} else {
		thread = &in.TargetID
	}
	if in.ExpectedRevision == 0 {
		err = q.QueryRow(ctx, `INSERT INTO community.likes(actor_id,thread_id,reply_id)
 VALUES($1,$2,$3) ON CONFLICT(actor_id,thread_id,reply_id) DO NOTHING RETURNING id,revision`,
			actor, thread, reply).Scan(&ref.ID, &ref.Revision)
	} else {
		err = q.QueryRow(ctx, `UPDATE community.likes SET active=$4,revision=revision+1,changed_at=clock_timestamp()
 WHERE actor_id=$1 AND thread_id IS NOT DISTINCT FROM $2 AND reply_id IS NOT DISTINCT FROM $3
 AND active<>$4 AND revision=$5 RETURNING id,revision`, actor, thread, reply, in.Active, in.ExpectedRevision).Scan(&ref.ID, &ref.Revision)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, api.ErrConflict
	}
	return ref, err
}

func (s *Store) ThreadLikes(ctx context.Context, viewer, thread uuid.UUID) (api.Reaction, error) {
	var like api.Reaction
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT
 (SELECT count(*) FROM community.likes WHERE thread_id=$1 AND active),
 COALESCE(l.active,false),COALESCE(l.revision,0)
 FROM (VALUES(1)) a(n) LEFT JOIN community.likes l ON l.actor_id=$2 AND l.thread_id=$1 AND l.reply_id IS NULL`, thread, viewer).
		Scan(&like.Count, &like.Active, &like.Revision)
	return like, err
}

func (s *Store) Replies(ctx context.Context, viewer, thread, reply uuid.UUID, p paging.Position) ([]domain.ReplyRow, error) {
	q := `SELECT r.id,r.author_id,r.body,r.revision,r.created_at,
 (SELECT count(*) FROM community.likes WHERE reply_id=r.id AND active),
 COALESCE(l.active,false),COALESCE(l.revision,0)
 FROM community.replies r LEFT JOIN community.likes l ON l.actor_id=$2 AND l.thread_id IS NULL AND l.reply_id=r.id
 WHERE r.thread_id=$1 AND r.status='published'`
	args := []any{thread, viewer, paging.Size + 1}
	if reply != uuid.Nil {
		q += " AND r.id=$4"
		args = append(args, reply)
	} else if p.ID != uuid.Nil {
		q += " AND (r.created_at,r.id)<($4,$5)"
		args = append(args, p.Time, p.ID)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, q+" ORDER BY r.created_at DESC,r.id DESC LIMIT $3", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.ReplyRow, 0, paging.Size+1)
	for rows.Next() {
		var row domain.ReplyRow
		r := &row.Reply
		if err = rows.Scan(&r.ID, &row.AuthorID, &r.Body, &r.Revision, &r.CreatedAt, &r.Like.Count, &r.Like.Active, &r.Like.Revision); err != nil {
			return nil, err
		}
		r.Mine = row.AuthorID == viewer
		r.CreatedAt = r.CreatedAt.UTC()
		out = append(out, row)
	}
	return out, rows.Err()
}
