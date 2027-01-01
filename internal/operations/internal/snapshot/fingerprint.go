package snapshot

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
)

// ReviewDigest covers all business data, counters, the new writer epoch
// and the quarantine audit record. A later activation must match the value
// printed by the successful restore, as well as the independent file digest.
func ReviewDigest(ctx context.Context, tx pgx.Tx) (string, error) {
	if err := configure(ctx, tx); err != nil {
		return "", err
	}
	tables, err := writeTables(ctx, tx, nil)
	if err != nil {
		return "", err
	}
	seqs, err := sequences(ctx, tx)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(struct {
		Tables    []Table
		Sequences []Sequence
	}{tables, seqs})
	if err != nil {
		return "", err
	}
	return sum(raw), nil
}
