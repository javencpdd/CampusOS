package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Store struct{ db *db.Database }

func New(d *db.Database) *Store { return &Store{db: d} }
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ErrHidden
	}
	var p *pgconn.PgError
	if errors.As(err, &p) && p.Code == "23505" {
		return api.ErrConflict
	}
	return err
}

// All membership changes lock the collection first. In a reader transaction
// this lock covers subsequent edition reads and permission decisions.
const readable = `c.enabled AND (c.audience='public' OR ($1::uuid<>'00000000-0000-0000-0000-000000000000'
 AND (c.audience='campus' OR (c.audience='selected' AND EXISTS
 (SELECT FROM knowledge.members m WHERE m.collection_id=c.id AND m.account_id=$1)))))`
const fields = `c.id,c.revision,c.name,c.audience,c.enabled`

func (s *Store) Directory(ctx context.Context, user uuid.UUID) ([]api.Collection, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT `+fields+` FROM knowledge.collections c WHERE `+readable+` ORDER BY c.name,c.id`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.Collection{}
	for rows.Next() {
		var c api.Collection
		if err := rows.Scan(&c.ID, &c.Revision, &c.Name, &c.Audience, &c.Enabled); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) Collections(ctx context.Context) ([]api.Managed, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT `+fields+`,ARRAY(SELECT m.account_id FROM knowledge.members m
 WHERE m.collection_id=c.id ORDER BY m.account_id) FROM knowledge.collections c ORDER BY c.name,c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.Managed{}
	for rows.Next() {
		var c api.Managed
		var ids []uuid.UUID
		if err := rows.Scan(&c.ID, &c.Revision, &c.Name, &c.Audience, &c.Enabled, &ids); err != nil {
			return nil, err
		}
		c.Members = make([]api.Member, len(ids))
		for i, id := range ids {
			c.Members[i].ID = id
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) Collection(ctx context.Context, user, id uuid.UUID, manage bool) (api.Collection, error) {
	var c api.Collection
	q := s.db.SQL(ctx)
	err := q.QueryRow(ctx, `SELECT `+fields+` FROM knowledge.collections c WHERE c.id=$1 FOR SHARE`, id).
		Scan(&c.ID, &c.Revision, &c.Name, &c.Audience, &c.Enabled)
	if err != nil {
		return api.Collection{}, translate(err)
	}
	if manage {
		return c, nil
	}
	// Use a fresh statement after waiting for a concurrent member change.
	var allowed bool
	err = q.QueryRow(ctx, `SELECT `+readable+` FROM knowledge.collections c WHERE c.id=$2`, user, id).Scan(&allowed)
	if err != nil {
		return api.Collection{}, translate(err)
	}
	if !allowed {
		return api.Collection{}, api.ErrHidden
	}
	return c, nil
}

func (s *Store) SaveCollection(ctx context.Context, id uuid.UUID, in api.SetCollection) (api.Reference, error) {
	q := s.db.SQL(ctx)
	var v api.Reference
	var err error
	if id == uuid.Nil {
		if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('knowledge.collections',0))`); err != nil {
			return v, err
		}
		err = q.QueryRow(ctx, `INSERT INTO knowledge.collections(name,audience,enabled)
  SELECT $1,$2,$3 WHERE (SELECT count(*) FROM knowledge.collections)<$4 RETURNING id,revision`,
			in.Name, in.Audience, in.Enabled, domain.MaxCollections).Scan(&v.ID, &v.Revision)
		if errors.Is(err, pgx.ErrNoRows) {
			return v, api.ErrFull
		}
	} else {
		err = q.QueryRow(ctx, `UPDATE knowledge.collections SET name=$3,audience=$4,enabled=$5,revision=revision+1
  WHERE id=$1 AND revision=$2 RETURNING id,revision`, id, in.ExpectedRevision, in.Name, in.Audience, in.Enabled).Scan(&v.ID, &v.Revision)
		if errors.Is(err, pgx.ErrNoRows) {
			return v, api.ErrConflict
		}
	}
	if err != nil {
		return v, translate(err)
	}
	if _, err = q.Exec(ctx, `DELETE FROM knowledge.members WHERE collection_id=$1`, v.ID); err != nil {
		return v, err
	}
	if len(in.Members) > 0 {
		_, err = q.Exec(ctx, `INSERT INTO knowledge.members(collection_id,account_id) SELECT $1,unnest($2::uuid[])`, v.ID, in.Members)
	}
	return v, translate(err)
}
