package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Executor is the SQL surface used by repositories. It cannot commit or
// rollback a transaction owned by the outer use case.
type Executor interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type Database struct{ pool *pgxpool.Pool }
type txKey struct{ owner *Database }

func New(pool *pgxpool.Pool) *Database { return &Database{pool: pool} }

func (d *Database) SQL(ctx context.Context) Executor {
	if tx, ok := ctx.Value(txKey{d}).(pgx.Tx); ok {
		return tx
	}
	return d.pool
}

// Within lets multiple domain commands share a transaction without making
// pgx part of their public interfaces. Pass the callback context down, never
// retain it or use it in concurrent goroutines. A nested scope is a savepoint.
func (d *Database) Within(ctx context.Context, fn func(context.Context) error) error {
	type beginner interface {
		Begin(context.Context) (pgx.Tx, error)
	}
	var b beginner = d.pool
	if tx, ok := ctx.Value(txKey{d}).(pgx.Tx); ok {
		b = tx
	}
	return pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error { return fn(context.WithValue(ctx, txKey{d}, tx)) })
}

// InTransaction protects commands that are only valid inside a shared
// workflow. It also rejects transactions belonging to another instance.
func (d *Database) InTransaction(ctx context.Context) bool {
	_, ok := ctx.Value(txKey{d}).(pgx.Tx)
	return ok
}

// ReadSnapshot keeps independently owned reads on one consistent snapshot.
// An offline caller already owns a repeatable-read transaction. The normal
// inspection path releases this read-only transaction before scanning files.
func (d *Database) ReadSnapshot(ctx context.Context, fn func(context.Context) error) error {
	if d.InTransaction(ctx) {
		return fn(ctx)
	}
	opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	return pgx.BeginTxFunc(ctx, d.pool, opts, func(tx pgx.Tx) error { return fn(context.WithValue(ctx, txKey{d}, tx)) })
}
