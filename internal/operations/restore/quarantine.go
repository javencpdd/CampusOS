package restore

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/platform/db"
)

// Step is implemented by a single data owner, without loading any host,
// network clients, extensions or scheduled jobs.
type Step func(context.Context, *db.Maintenance) error

type Policy struct {
	Identity, Events, Knowledge, Inference, Extensions, Connectors Step
}

func (p Policy) Quarantine(ctx context.Context, tx pgx.Tx) (map[string]int64, error) {
	changes, err := db.NewMaintenance(ctx, tx)
	if err != nil {
		return nil, err
	}
	steps := []Step{p.Identity, p.Events, p.Knowledge, p.Inference, p.Extensions, p.Connectors}
	for _, run := range steps {
		if run == nil {
			return nil, errors.New("missing recovery owner")
		}
	}
	for _, run := range steps {
		if err := run(ctx, changes); err != nil {
			return nil, err
		}
	}
	return changes.Counts(), nil
}
