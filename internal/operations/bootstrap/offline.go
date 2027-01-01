package bootstrap

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/migrations/modular"
)

// Survey verifies the entire migration chain even for an instance that
// must not be served. Its status is available only under the offline lock.
func Survey(ctx context.Context, tx pgx.Tx) (Status, error) {
	return offline(ctx, tx, survey)
}

// InstallEmpty applies the embedded DDL inside the restore transaction.
// Import failures therefore cannot strand an active empty installation.
func InstallEmpty(ctx context.Context, tx pgx.Tx) (Status, error) {
	return offline(ctx, tx, install)
}

func offline(ctx context.Context, tx pgx.Tx, action mode) (Status, error) {
	if err := db.RequireExclusive(ctx, tx); err != nil {
		return Status{}, err
	}
	chain, err := modular.Chain()
	if err != nil {
		return Status{}, err
	}
	var result Status
	err = runTx(ctx, tx, action, chain, &result)
	return result, err
}
