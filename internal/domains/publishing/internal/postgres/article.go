package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/publishing/api"
	"github.com/campusos/CampusOS/internal/domains/publishing/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Store struct{ db *db.Database }

func New(d *db.Database) *Store { return &Store{db: d} }

func (s *Store) Document(ctx context.Context, v api.Version) ([]api.Block, error) {
	var blocks []api.Block
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT r.blocks FROM publishing.articles a
 JOIN publishing.revisions r ON a.thread_id=r.thread_id AND a.current_revision=r.revision
 WHERE a.thread_id=$1 AND a.current_revision<=$2`, v.ID, v.Revision).Scan(&blocks)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, api.ErrHidden
	}
	return blocks, err
}

func (s *Store) Files(ctx context.Context, id uuid.UUID) ([]domain.Link, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT id,object_id,name,media_type,size_bytes,caption,inline_image
 FROM publishing.attachments WHERE thread_id=$1 ORDER BY position`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Link{}
	for rows.Next() {
		var f domain.Link
		if err = rows.Scan(&f.ID, &f.ObjectID, &f.Name, &f.MediaType, &f.Size, &f.Caption, &f.Inline); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) Save(ctx context.Context, v api.Version, blocks []api.Block, files []domain.Link) error {
	q := s.db.SQL(ctx)
	var err error
	if v.Revision == 1 {
		_, err = q.Exec(ctx, "INSERT INTO publishing.articles(thread_id,current_revision) VALUES($1,1)", v.ID)
	} else {
		tag, e := q.Exec(ctx, "UPDATE publishing.articles SET current_revision=$2,updated_at=clock_timestamp() WHERE thread_id=$1 AND current_revision<$2", v.ID, v.Revision)
		if e != nil {
			return e
		}
		if tag.RowsAffected() != 1 {
			return api.ErrConflict
		}
		_, err = q.Exec(ctx, "DELETE FROM publishing.attachments WHERE thread_id=$1", v.ID)
	}
	if err != nil {
		return err
	}
	if _, err = q.Exec(ctx, "INSERT INTO publishing.revisions(thread_id,revision,blocks) VALUES($1,$2,$3)", v.ID, v.Revision, blocks); err != nil {
		return err
	}
	for i, f := range files {
		if _, err = q.Exec(ctx, `INSERT INTO publishing.attachments(id,thread_id,object_id,position,name,media_type,size_bytes,caption,inline_image)
  VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, f.ID, v.ID, f.ObjectID, i, f.Name, f.MediaType, f.Size, f.Caption, f.Inline); err != nil {
			return err
		}
	}
	return nil
}
