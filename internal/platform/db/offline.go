package db

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/platform/config"
)

// Offline pins all domain reads, file inspections and COPY streams to the
// same PostgreSQL connection and repeatable-read snapshot. The callback
// must finish before the supplied context and transaction are released.
func Offline(ctx context.Context, cfg config.Config, fn func(context.Context, *Database, pgx.Tx) error) error {
	open, cancel := context.WithTimeout(ctx, cfg.StartTimeout)
	pool, err := OpenMaintenance(open, cfg)
	cancel()
	if err != nil {
		return err
	}
	defer pool.Close()
	d := New(pool)
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead}, func(tx pgx.Tx) error {
		if err := RequireExclusive(ctx, tx); err != nil {
			return err
		}
		return fn(context.WithValue(ctx, txKey{d}, tx), d, tx)
	})
}
