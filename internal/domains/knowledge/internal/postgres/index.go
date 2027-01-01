package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
)

func (s *Store) MaterialIDs(ctx context.Context, scope, after uuid.UUID, limit int) ([]uuid.UUID, error) {
	sql := `SELECT id FROM knowledge.materials WHERE id>$1`
	args := []any{after, limit}
	if scope != uuid.Nil {
		sql += ` AND collection_id=$3`
		args = append(args, scope)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, sql+` ORDER BY id LIMIT $2`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

// Workers read only the active publication. For readers, lock any affected
// collections before evaluating the membership predicate in a fresh snapshot.
func (s *Store) Materials(ctx context.Context, ids []uuid.UUID, user uuid.UUID, worker bool) ([]domain.Source, error) {
	q := s.db.SQL(ctx)
	sql := `SELECT m.id,m.published_revision,c.id,c.revision,m.published_at,v.title,v.origin,v.body
 FROM knowledge.materials m JOIN knowledge.material_versions v ON v.material_id=m.id AND v.revision=m.published_revision
 JOIN knowledge.collections c ON c.id=m.collection_id WHERE m.id=ANY($2::uuid[]) AND c.enabled AND v.action='publish'`
	if !worker {
		if _, err := q.Exec(ctx, `SELECT id FROM knowledge.collections WHERE id IN
   (SELECT collection_id FROM knowledge.materials WHERE id=ANY($1::uuid[])) ORDER BY id FOR SHARE`, ids); err != nil {
			return nil, err
		}
	}
	rows, err := q.Query(ctx, sql+` AND ($3 OR (`+readable+`)) ORDER BY m.id FOR SHARE OF c,m`, user, ids, worker)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Source, error) {
		var v domain.Source
		err := row.Scan(&v.Reference.ID, &v.Reference.Revision, &v.Scope.ID, &v.Scope.Revision, &v.Time, &v.Title, &v.Origin, &v.Body)
		v.Time = v.Time.UTC()
		return v, err
	})
}

// Direct updates and scoped rebuilds take the same transaction locks before
// loading current facts. Waiting writers re-read the source after acquiring
// the lock, so cleanup from an older event cannot erase a newer entry.
func (s *Store) LockSources(ctx context.Context, kind string, ids []uuid.UUID) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('knowledge/'||$1::text||'/'||id::text,0))
 FROM unnest($2::uuid[]) id ORDER BY id`, kind, ids)
	return err
}

func (s *Store) Project(ctx context.Context, kind string, ids []uuid.UUID, values []domain.Source) error {
	q := s.db.SQL(ctx)
	visible := make([]uuid.UUID, 0, len(values))
	for _, v := range values {
		visible = append(visible, v.Reference.ID)
		terms := domain.Terms(v.Title, v.Origin, v.Body)
		_, err := q.Exec(ctx, `INSERT INTO knowledge.search_items AS old(kind,source_id,revision,scope_id,scope_revision,source_time,terms)
   VALUES($1,$2,$3,$4,$5,$6,$7)
   ON CONFLICT(kind,source_id) DO UPDATE SET revision=excluded.revision,scope_id=excluded.scope_id,
    scope_revision=excluded.scope_revision,source_time=excluded.source_time,terms=excluded.terms
   WHERE (old.revision,old.scope_id,old.scope_revision,old.source_time,old.terms)
   IS DISTINCT FROM (excluded.revision,excluded.scope_id,excluded.scope_revision,excluded.source_time,excluded.terms)`,
			kind, v.Reference.ID, v.Reference.Revision, v.Scope.ID, v.Scope.Revision, v.Time, terms)
		if err != nil {
			return err
		}
	}
	_, err := q.Exec(ctx, `DELETE FROM knowledge.search_items WHERE kind=$1 AND source_id=ANY($2::uuid[]) AND source_id<>ALL($3::uuid[])`,
		kind, ids, visible)
	return err
}

func (s *Store) Start(ctx context.Context, kind string, scope uuid.UUID) (api.Reference, error) {
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO knowledge.index_runs AS r(kind,scope_id) VALUES($1,$2)
 ON CONFLICT(kind,scope_id) DO UPDATE SET revision=r.revision+1,updated_at=clock_timestamp(),processed=0,
 last_id=DEFAULT,finished=false RETURNING id,revision`, kind, scope).Scan(&ref.ID, &ref.Revision)
	return ref, err
}

func (s *Store) Run(ctx context.Context, ref api.Reference) (domain.Run, bool, error) {
	var run domain.Run
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT kind,scope_id,last_id FROM knowledge.index_runs
 WHERE id=$1 AND revision=$2 AND NOT finished FOR UPDATE`, ref.ID, ref.Revision).
		Scan(&run.Kind, &run.Scope, &run.Last)
	if errors.Is(err, pgx.ErrNoRows) {
		return run, false, nil
	}
	run.Reference = ref
	return run, err == nil, err
}

func (s *Store) Advance(ctx context.Context, run domain.Run) (api.Reference, error) {
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE knowledge.index_runs SET last_id=$3,processed=processed+$4,finished=$5,
 updated_at=clock_timestamp(),revision=revision+1 WHERE id=$1 AND revision=$2 RETURNING id,revision`,
		run.ID, run.Revision, run.Last, run.Processed, run.Finished).Scan(&ref.ID, &ref.Revision)
	return ref, err
}

func (s *Store) Status(ctx context.Context) (api.IndexStatus, error) {
	q := s.db.SQL(ctx)
	rows, err := q.Query(ctx, `SELECT id,revision,kind,processed,finished,updated_at FROM knowledge.index_runs
 WHERE scope_id=$1 ORDER BY kind`, uuid.Nil)
	if err != nil {
		return api.IndexStatus{}, err
	}
	defer rows.Close()
	out := api.IndexStatus{Runs: []api.Progress{}}
	for rows.Next() {
		var p api.Progress
		if err := rows.Scan(&p.ID, &p.Revision, &p.Kind, &p.Processed, &p.Finished, &p.UpdatedAt); err != nil {
			return api.IndexStatus{}, err
		}
		p.UpdatedAt = p.UpdatedAt.UTC()
		out.Runs = append(out.Runs, p)
	}
	if err := rows.Err(); err != nil {
		return api.IndexStatus{}, err
	}
	err = q.QueryRow(ctx, `SELECT count(*) FROM knowledge.index_runs WHERE scope_id<>$1 AND NOT finished`, uuid.Nil).Scan(&out.PendingScopes)
	return out, err
}
