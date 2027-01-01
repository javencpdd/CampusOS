package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
)

func (s *Store) Choice(ctx context.Context, owner, id uuid.UUID, write bool) (api.DocumentChoice, error) {
	q := s.db.SQL(ctx)
	lock := " FOR SHARE"
	if write {
		// Serialize capacity decisions for this owner, including first grants.
		if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('knowledge.documents/'||$1,0))`, owner.String()); err != nil {
			return api.DocumentChoice{}, err
		}
		lock = " FOR UPDATE"
	}
	var v api.DocumentChoice
	err := q.QueryRow(ctx, `SELECT document_id,revision,document_revision,mode FROM knowledge.document_grants
 WHERE owner_id=$1 AND document_id=$2`+lock, owner, id).Scan(&v.ID, &v.Revision, &v.DocumentRevision, &v.Mode)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.DocumentChoice{ID: id, Mode: domain.Off}, nil
	}
	return v, err
}

func (s *Store) Selected(ctx context.Context, owner uuid.UUID) ([]api.DocumentChoice, error) {
	rows, err := s.db.SQL(ctx).Query(ctx, `SELECT document_id,revision,document_revision,mode
 FROM knowledge.document_grants WHERE owner_id=$1 AND mode<>'off'
 ORDER BY document_id LIMIT $2 FOR SHARE`, owner, domain.MaxSelections+1)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.DocumentChoice, error) {
		var v api.DocumentChoice
		err := row.Scan(&v.ID, &v.Revision, &v.DocumentRevision, &v.Mode)
		return v, err
	})
	if len(out) > domain.MaxSelections {
		return nil, api.ErrCapacity
	}
	return out, err
}

func (s *Store) SaveChoice(ctx context.Context, owner, id uuid.UUID, in api.ChooseDocument) (api.Reference, error) {
	q := s.db.SQL(ctx)
	var out api.Reference
	if in.Mode != domain.Off {
		var n int
		err := q.QueryRow(ctx, `SELECT count(*) FROM knowledge.document_grants
   WHERE owner_id=$1 AND document_id<>$2 AND mode<>'off'`, owner, id).Scan(&n)
		if err != nil {
			return out, err
		}
		if n >= domain.MaxSelections {
			return out, api.ErrCapacity
		}
	}
	err := q.QueryRow(ctx, `INSERT INTO knowledge.document_grants AS g(owner_id,document_id,document_revision,mode)
 VALUES($1,$2,$3,$4) ON CONFLICT(document_id) DO UPDATE SET document_revision=excluded.document_revision,
 mode=excluded.mode,revision=g.revision+1,changed_at=clock_timestamp()
 WHERE g.owner_id=excluded.owner_id AND g.revision=$5 RETURNING id,revision`,
		owner, id, in.DocumentRevision, in.Mode, in.ExpectedRevision).Scan(&out.ID, &out.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, api.ErrConflict
	}
	return out, err
}

// An old event can invalidate grants for older revisions only. Restoring
// a document or selecting an earlier file cannot renew any prior choice.
func (s *Store) Invalidate(ctx context.Context, id uuid.UUID, revision int64) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `UPDATE knowledge.document_grants SET mode='off',revision=revision+1,changed_at=clock_timestamp()
 WHERE document_id=$1 AND document_revision<$2 AND mode<>'off'`, id, revision)
	return err
}
