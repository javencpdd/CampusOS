// Package db owns the application's PostgreSQL pool and its startup check.
package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/observability/trace"
)

var (
	ErrUnavailable = errors.New("PostgreSQL startup check failed")
	ErrBusy        = errors.New("instance in use: stop services and other maintenance commands first")
	ErrConfig      = errors.New("invalid PostgreSQL connection settings")
)

type admissionError struct{ error }

func (e admissionError) Unwrap() error { return e.error }

// Open returns only after a round trip. pgxpool construction alone is lazy.
func Open(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	return open(ctx, cfg, false, nil)
}

// OpenService revalidates admission after any loss of all live connections.
// The callback runs only when a physical connection joins the pool.
func OpenService(ctx context.Context, cfg config.Config, admit func(context.Context, *pgx.Conn) error) (*pgxpool.Pool, error) {
	return open(ctx, cfg, false, admit)
}

// OpenMaintenance takes an exclusive database-local lock on its single
// connection. The caller must keep the operation on one transaction.
func OpenMaintenance(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	return open(ctx, cfg, true, nil)
}

func open(ctx context.Context, cfg config.Config, exclusive bool, admit func(context.Context, *pgx.Conn) error) (*pgxpool.Pool, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	pc, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, ErrConfig
	}
	pc.MaxConns = cfg.MaxConnections
	// Session locks are released when PostgreSQL closes the connection.
	// 178260/1 is schema migration and /2 belongs to the first administrator.
	lock := "SELECT pg_try_advisory_lock_shared(178260,310)"
	if exclusive {
		lock = "SELECT pg_try_advisory_lock(178260,310)"
		pc.MaxConns = 1
	}
	pc.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		var ok bool
		if err := c.QueryRow(ctx, lock).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return ErrBusy
		}
		if admit != nil {
			if err := admit(ctx, c); err != nil {
				return admissionError{err}
			}
		}
		return nil
	}
	pc.MinConns = 0
	pc.MinIdleConns = 0
	pc.ConnConfig.ConnectTimeout = cfg.StartTimeout
	pc.ConnConfig.Tracer = trace.Queries{}
	pc.ConnConfig.RuntimeParams["application_name"] = "campusos"
	pool, err := pgxpool.NewWithConfig(ctx, pc)
	if err != nil {
		return nil, ErrConfig
	}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		if errors.Is(err, ErrBusy) {
			return nil, ErrBusy
		}
		var refusal admissionError
		if errors.As(err, &refusal) {
			return nil, refusal.error
		}
		return nil, errors.Join(ErrUnavailable, ctx.Err())
	}
	return pool, nil
}
