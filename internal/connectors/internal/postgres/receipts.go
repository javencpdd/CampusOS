package postgres

import (
	"bytes"
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/domain"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

// Lock even missing keys so two equal requests cannot compute distinct
// source lists while the index changes. Hold only within the read transaction.
func (s *Store) Replay(ctx context.Context, r domain.Receipt) ([]knowledge.Citation, bool, error) {
	q := s.db.SQL(ctx)
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`,
		"connectors.receipts/"+r.Binding.ID.String()+"/"+r.RequestID.String()); err != nil {
		return nil, false, err
	}
	var v domain.Receipt
	err := q.QueryRow(ctx, `SELECT binding_revision,operation,input_digest,sources FROM connectors.receipts
 WHERE binding_id=$1 AND request_id=$2`, r.Binding.ID, r.RequestID).Scan(&v.Binding.Revision, &v.Operation, &v.Digest, &v.Sources)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if v.Binding.Revision != r.Binding.Revision || v.Operation != r.Operation || !bytes.Equal(v.Digest, r.Digest) {
		return nil, false, api.ErrConflict
	}
	return v.Sources, true, nil
}

func (s *Store) SaveReceipt(ctx context.Context, r domain.Receipt) error {
	_, err := s.db.SQL(ctx).Exec(ctx, `INSERT INTO connectors.receipts
 (binding_id,binding_revision,request_id,operation,input_digest,sources,correlation_id)
 VALUES ($1,$2,$3,$4,$5,$6,$7)`, r.Binding.ID, r.Binding.Revision, r.RequestID, r.Operation, r.Digest, r.Sources, r.CorrelationID)
	return err
}

func (s *Store) Records(ctx context.Context, p paging.Position) ([]api.Record, error) {
	query := `SELECT id,binding_id,binding_revision,request_id,operation,jsonb_array_length(sources),correlation_id,recorded_at
 FROM connectors.receipts`
	args := []any{paging.Size + 1}
	if p.ID != uuid.Nil {
		query += ` WHERE (recorded_at,id)<($2,$3)`
		args = append(args, p.Time, p.ID)
	}
	rows, err := s.db.SQL(ctx).Query(ctx, query+` ORDER BY recorded_at DESC,id DESC LIMIT $1`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.Record, error) {
		var v api.Record
		err := row.Scan(&v.ID, &v.Binding.ID, &v.Binding.Revision, &v.RequestID, &v.Operation, &v.Count, &v.CorrelationID, &v.RecordedAt)
		return v, err
	})
}
