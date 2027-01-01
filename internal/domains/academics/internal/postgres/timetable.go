package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/academics/api"
)

// This lock covers a user's whole timetable. An item lock alone cannot
// prevent two concurrent insertions into the same free interval.
func (s *Store) Timetable(ctx context.Context, owner, term uuid.UUID, edit bool) (api.Reference, error) {
	sql := s.db.SQL(ctx)
	mode := " FOR SHARE"
	if edit {
		if _, err := sql.Exec(ctx, `INSERT INTO academics.timetables(term_id,owner_id) VALUES($1,$2)
 ON CONFLICT (term_id,owner_id) DO NOTHING`, term, owner); err != nil {
			return api.Reference{}, err
		}
		mode = " FOR UPDATE"
	}
	var ref api.Reference
	err := sql.QueryRow(ctx, "SELECT id,revision FROM academics.timetables WHERE owner_id=$1 AND term_id=$2"+mode, owner, term).Scan(&ref.ID, &ref.Revision)
	if !edit && errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, nil
	}
	return ref, err
}
func (s *Store) Entries(ctx context.Context, id uuid.UUID) ([]api.Entry, error) {
	out := []api.Entry{}
	if id == uuid.Nil {
		return out, nil
	}
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT id,title,location,teacher,begins,ends,weekday,first_week,last_week,step,
 COALESCE(to_char(on_date,'YYYY-MM-DD'),'') FROM academics.entries WHERE timetable_id=$1 ORDER BY begins,id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var e api.Entry
		if err := rows.Scan(&e.ID, &e.Title, &e.Location, &e.Teacher, &e.Begins, &e.Ends, &e.Weekday, &e.FirstWeek, &e.LastWeek, &e.Step, &e.Date); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) SaveEntry(ctx context.Context, id, entry uuid.UUID, d api.Detail) error {
	query := `INSERT INTO academics.entries(timetable_id,title,location,teacher,begins,ends,weekday,first_week,last_week,step,on_date)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,nullif($11,'')::date)`
	args := []any{id, d.Title, d.Location, d.Teacher, d.Begins, d.Ends, d.Weekday, d.FirstWeek, d.LastWeek, d.Step, d.Date}
	if entry != uuid.Nil {
		query = `UPDATE academics.entries SET title=$2,location=$3,teacher=$4,begins=$5,ends=$6,weekday=$7,first_week=$8,last_week=$9,step=$10,on_date=nullif($11,'')::date
 WHERE timetable_id=$1 AND id=$12`
		args = append(args, entry)
	}
	tag, err := s.db.SQL(ctx).Exec(ctx, query, args...)
	if err == nil && tag.RowsAffected() != 1 {
		return api.ErrHidden
	}
	return err
}
func (s *Store) RemoveEntry(ctx context.Context, id, entry uuid.UUID) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, "DELETE FROM academics.entries WHERE timetable_id=$1 AND id=$2", id, entry)
	if err == nil && tag.RowsAffected() != 1 {
		return api.ErrHidden
	}
	return err
}
func (s *Store) Advance(ctx context.Context, ref api.Reference) error {
	tag, err := s.db.SQL(ctx).Exec(ctx, "UPDATE academics.timetables SET revision=revision+1 WHERE id=$1 AND revision=$2", ref.ID, ref.Revision)
	if err == nil && tag.RowsAffected() != 1 {
		return api.ErrConflict
	}
	return err
}
