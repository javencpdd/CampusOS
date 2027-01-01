package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

// Every mutation starts with a shared collection lock. Saving a draft
// leaves the published pointer and its original timestamp untouched.
func (s *Store) Save(ctx context.Context, editor, id uuid.UUID, in api.Write) (api.Reference, error) {
	q := s.db.SQL(ctx)
	var v api.Reference
	var err error
	if id == uuid.Nil {
		err = q.QueryRow(ctx, `INSERT INTO knowledge.materials(collection_id,published_revision,published_at)
   VALUES ($1,CASE WHEN $2 THEN 1 END,CASE WHEN $2 THEN clock_timestamp() END)
   RETURNING id,revision`, in.Collection.ID, in.Action == "publish").Scan(&v.ID, &v.Revision)
	} else {
		err = q.QueryRow(ctx, `UPDATE knowledge.materials SET revision=revision+1,updated_at=clock_timestamp(),
    published_revision=CASE $4 WHEN 'publish' THEN revision+1 WHEN 'withdraw' THEN NULL ELSE published_revision END,
    published_at=CASE $4 WHEN 'publish' THEN clock_timestamp() WHEN 'withdraw' THEN NULL ELSE published_at END
    WHERE id=$1 AND collection_id=$2 AND revision=$3 AND ($4<>'withdraw' OR published_revision IS NOT NULL)
    RETURNING id,revision`, id, in.Collection.ID, in.ExpectedRevision, in.Action).Scan(&v.ID, &v.Revision)
		if errors.Is(err, pgx.ErrNoRows) {
			return v, api.ErrConflict
		}
	}
	if err != nil {
		return v, translate(err)
	}
	if in.Action == "withdraw" {
		err = q.QueryRow(ctx, `SELECT title,origin,body FROM knowledge.material_versions WHERE material_id=$1 AND revision=$2`,
			id, in.ExpectedRevision).Scan(&in.Title, &in.Origin, &in.Body)
		if err != nil {
			return v, err
		}
	}
	_, err = q.Exec(ctx, `INSERT INTO knowledge.material_versions(material_id,revision,action,title,origin,body,editor_id)
 VALUES($1,$2,$3,$4,$5,$6,$7)`, v.ID, v.Revision, in.Action, in.Title, in.Origin, in.Body, editor)
	return v, translate(err)
}

func (s *Store) List(ctx context.Context, id uuid.UUID, manage bool, pos paging.Position) ([]api.Record, error) {
	sql := `SELECT m.id,m.published_revision,v.title,v.origin,m.published_at,v.action,m.published_revision
 FROM knowledge.materials m JOIN knowledge.material_versions v ON v.material_id=m.id AND v.revision=m.published_revision
 WHERE m.collection_id=$1 AND m.published_revision IS NOT NULL AND v.action='publish'
 AND ($2 OR (m.published_at,m.id)<($3,$4)) ORDER BY m.published_at DESC,m.id DESC LIMIT $5`
	if manage {
		sql = `SELECT m.id,m.revision,v.title,v.origin,m.updated_at,v.action,coalesce(m.published_revision,0)
   FROM knowledge.materials m JOIN knowledge.material_versions v ON v.material_id=m.id AND v.revision=m.revision
   WHERE m.collection_id=$1 AND ($2 OR (m.updated_at,m.id)<($3,$4))
   ORDER BY m.updated_at DESC,m.id DESC LIMIT $5`
	}
	rows, err := s.db.SQL(ctx).Query(ctx, sql, id, pos.ID == uuid.Nil, pos.Time, pos.ID, paging.Size+1)
	if err != nil {
		return nil, err
	}
	return read(rows)
}

func read(rows pgx.Rows) ([]api.Record, error) {
	defer rows.Close()
	out := []api.Record{}
	for rows.Next() {
		var r api.Record
		if err := rows.Scan(&r.ID, &r.Revision, &r.Title, &r.Origin, &r.Time, &r.Action, &r.PublishedRevision); err != nil {
			return nil, err
		}
		r.Time = r.Time.UTC()
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) History(ctx context.Context, id uuid.UUID, before int64) ([]api.Record, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT m.id,v.revision,v.title,v.origin,v.recorded_at,v.action,coalesce(m.published_revision,0)
 FROM knowledge.materials m JOIN knowledge.material_versions v ON v.material_id=m.id WHERE m.id=$1
 AND v.revision<$2 ORDER BY v.revision DESC LIMIT $3`, id, before, paging.Size+1)
	if err != nil {
		return nil, err
	}
	return read(rows)
}

func (s *Store) Revision(ctx context.Context, ref api.Reference) (api.Revision, error) {
	var r api.Revision
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT m.id,v.revision,v.title,v.origin,v.recorded_at,v.action,coalesce(m.published_revision,0),v.body,c.id,c.revision
 FROM knowledge.materials m JOIN knowledge.material_versions v ON v.material_id=m.id
 JOIN knowledge.collections c ON c.id=m.collection_id WHERE m.id=$1 AND v.revision=$2`, ref.ID, ref.Revision).
		Scan(&r.ID, &r.Revision, &r.Title, &r.Origin, &r.Time, &r.Action, &r.PublishedRevision, &r.Body, &r.Collection.ID, &r.Collection.Revision)
	r.Time = r.Time.UTC()
	return r, translate(err)
}

func (s *Store) Edition(ctx context.Context, user uuid.UUID, ref api.Reference) (api.Edition, error) {
	var out api.Edition
	var collection uuid.UUID
	q := s.db.SQL(ctx)
	err := q.QueryRow(ctx, `SELECT collection_id FROM knowledge.materials WHERE id=$1`, ref.ID).Scan(&collection)
	if err != nil {
		return out, translate(err)
	}
	c, err := s.Collection(ctx, user, collection, false)
	if err != nil {
		return out, err
	}
	err = q.QueryRow(ctx, `SELECT m.id,m.published_revision,v.title,v.origin,m.published_at,v.body FROM knowledge.materials m
 JOIN knowledge.material_versions v ON v.material_id=m.id AND v.revision=m.published_revision
 WHERE m.id=$1 AND m.published_revision=$2 AND m.collection_id=$3 AND v.action='publish' FOR SHARE OF m`, ref.ID, ref.Revision, c.ID).
		Scan(&out.ID, &out.Revision, &out.Title, &out.Origin, &out.Time, &out.Body)
	if err != nil {
		return api.Edition{}, translate(err)
	}
	out.Collection = c
	out.Time = out.Time.UTC()
	return out, nil
}
