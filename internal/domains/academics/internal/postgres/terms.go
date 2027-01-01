package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/campusos/CampusOS/internal/domains/academics/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Store struct{ db *db.Database }

func New(d *db.Database) *Store { return &Store{db: d} }

const termFields = `t.id,t.revision,t.name,to_char(t.starts_on,'YYYY-MM-DD'),t.weeks,t.closed`

func (s *Store) Terms(ctx context.Context) ([]api.Term, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, "SELECT "+termFields+`,
 COALESCE(to_char(a.on_date,'YYYY-MM-DD'),''),COALESCE(to_char(a.follows,'YYYY-MM-DD'),''),COALESCE(a.reason,'')
 FROM academics.terms t LEFT JOIN academics.adjustments a ON a.term_id=t.id
 ORDER BY t.starts_on DESC,t.id,a.on_date`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.Term{}
	for rows.Next() {
		var v api.Term
		var a api.Adjustment
		if err := rows.Scan(&v.ID, &v.Revision, &v.Name, &v.StartsOn, &v.Weeks, &v.Closed, &a.Date, &a.Follows, &a.Reason); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].ID != v.ID {
			v.Adjustments = []api.Adjustment{}
			out = append(out, v)
		}
		if a.Date != "" {
			last := &out[len(out)-1]
			last.Adjustments = append(last.Adjustments, a)
		}
	}
	return out, rows.Err()
}

// All personal writes and reads lock the term first, including its
// adjustment set. Calendar changes wait for those transactions to finish.
func (s *Store) Term(ctx context.Context, id uuid.UUID, edit bool) (api.Term, error) {
	sql := s.db.SQL(ctx)
	mode := " FOR SHARE"
	if edit {
		mode = " FOR UPDATE"
	}
	var t api.Term
	err := sql.QueryRow(ctx, "SELECT "+termFields+" FROM academics.terms t WHERE t.id=$1"+mode, id).
		Scan(&t.ID, &t.Revision, &t.Name, &t.StartsOn, &t.Weeks, &t.Closed)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Term{}, api.ErrHidden
	}
	if err != nil {
		return api.Term{}, err
	}
	rows, err := sql.Query(ctx, `SELECT to_char(on_date,'YYYY-MM-DD'),COALESCE(to_char(follows,'YYYY-MM-DD'),''),reason
 FROM academics.adjustments WHERE term_id=$1 ORDER BY on_date`, id)
	if err != nil {
		return api.Term{}, err
	}
	defer rows.Close()
	t.Adjustments = []api.Adjustment{}
	for rows.Next() {
		var a api.Adjustment
		if err := rows.Scan(&a.Date, &a.Follows, &a.Reason); err != nil {
			return api.Term{}, err
		}
		t.Adjustments = append(t.Adjustments, a)
	}
	return t, rows.Err()
}
func (s *Store) Fits(ctx context.Context, id uuid.UUID, start string, weeks int) (bool, error) {
	var fits bool
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT NOT EXISTS (
 SELECT 1 FROM academics.timetables b JOIN academics.entries e ON e.timetable_id=b.id
 WHERE b.term_id=$1 AND (e.last_week>$3 OR e.on_date<$2::text::date OR e.on_date>=$2::text::date+$3*7))`, id, start, weeks).Scan(&fits)
	return fits, err
}

func (s *Store) SaveTerm(ctx context.Context, id uuid.UUID, in api.Manage) (api.Reference, error) {
	sql := s.db.SQL(ctx)
	var out api.Reference
	var err error
	if id == uuid.Nil {
		err = sql.QueryRow(ctx, `INSERT INTO academics.terms(name,starts_on,weeks,closed)
 VALUES($1,$2::text::date,$3,$4) RETURNING id,revision`, in.Name, in.StartsOn, in.Weeks, in.Closed).Scan(&out.ID, &out.Revision)
	} else {
		err = sql.QueryRow(ctx, `UPDATE academics.terms SET name=$1,starts_on=$2::text::date,weeks=$3,closed=$4,revision=revision+1
 WHERE id=$5 AND revision=$6 RETURNING id,revision`, in.Name, in.StartsOn, in.Weeks, in.Closed, id, in.ExpectedRevision).Scan(&out.ID, &out.Revision)
	}
	var pg *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) || errors.As(err, &pg) && pg.Code == "23505" {
		return api.Reference{}, api.ErrConflict
	}
	if err != nil {
		return api.Reference{}, err
	}
	if id != uuid.Nil {
		if _, err := sql.Exec(ctx, "DELETE FROM academics.adjustments WHERE term_id=$1", id); err != nil {
			return api.Reference{}, err
		}
	}
	if len(in.Adjustments) > 0 {
		dates, source, reasons := []string{}, []string{}, []string{}
		for _, a := range in.Adjustments {
			dates = append(dates, a.Date)
			source = append(source, a.Follows)
			reasons = append(reasons, a.Reason)
		}
		_, err = sql.Exec(ctx, `INSERT INTO academics.adjustments(term_id,on_date,follows,reason)
 SELECT $1,d::date,nullif(src,'')::date,label FROM unnest($2::text[],$3::text[],$4::text[]) x(d,src,label)`, out.ID, dates, source, reasons)
	}
	return out, err
}
