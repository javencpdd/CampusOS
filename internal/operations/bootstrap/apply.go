// Package bootstrap is the only migration runner for clean installations.
// Services use Check. Only an explicit operator command may call Apply.
package bootstrap

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/migrations/modular"
)

var (
	ErrNotEmpty      = errors.New("database is not an empty modular installation target")
	ErrUninitialized = errors.New("database not initialized: run campusosctl instance init")
	ErrDrift         = errors.New("database does not match the modular migration history")
	ErrPending       = errors.New("pending database migrations: run campusosctl instance init")
)

type Status struct {
	Instance Instance
	Version  int
	Applied  int
}

func Apply(ctx context.Context, pool *pgxpool.Pool) (Status, error) {
	return run(ctx, pool, true)
}

func Check(ctx context.Context, pool *pgxpool.Pool) (Status, error) {
	return run(ctx, pool, false)
}

func run(ctx context.Context, pool *pgxpool.Pool, apply bool) (Status, error) {
	chain, err := modular.Chain()
	if err != nil {
		return Status{}, err
	}
	return runChain(ctx, pool, apply, chain)
}

func runChain(ctx context.Context, pool *pgxpool.Pool, apply bool, chain []modular.Step) (Status, error) {
	mode := check
	opts := pgx.TxOptions{IsoLevel: pgx.ReadCommitted, AccessMode: pgx.ReadOnly}
	if apply {
		mode = upgrade
		opts.AccessMode = pgx.ReadWrite
	}
	var result Status
	err := pgx.BeginTxFunc(ctx, pool, opts, func(tx pgx.Tx) error {
		return runTx(ctx, tx, mode, chain, &result)
	})
	return result, err
}

type mode int

const (
	check mode = iota
	upgrade
	survey
	install
)

func runTx(ctx context.Context, tx pgx.Tx, action mode, chain []modular.Step, result *Status) error {
	if _, err := tx.Exec(ctx, "SET LOCAL search_path = pg_catalog"); err != nil {
		return err
	}
	// Take the same lock as the installed migration scripts. Read committed
	// gives the waiter a fresh snapshot after a concurrent initialization.
	lock := "SELECT pg_advisory_xact_lock_shared(178260,1)"
	if action == upgrade || action == install {
		lock = "SELECT pg_advisory_xact_lock(178260,1)"
	}
	if _, err := tx.Exec(ctx, lock); err != nil {
		return err
	}
	version, err := inspect(ctx, tx, chain)
	if err != nil {
		return err
	}
	if action == install && version != 0 {
		return ErrNotEmpty
	}
	result.Version = version
	if version >= instanceMigration {
		result.Instance, err = instance(ctx, tx)
		if err != nil {
			return err
		}
		if action != survey {
			if err = result.Instance.Active(); err != nil {
				return err
			}
		}
	}
	if action == check || action == survey {
		if version == 0 {
			return ErrUninitialized
		}
		if version < len(chain) {
			return ErrPending
		}
		return nil
	}
	for _, step := range chain[version:] {
		if _, err = tx.Exec(ctx, step.SQL); err != nil {
			return fmt.Errorf("apply %s: %w", step.Name, err)
		}
		digest, err := structure(ctx, tx)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO operations.schema_history
    (version,name,checksum,structure) VALUES($1,$2,$3,$4)`, step.Version, step.Name, step.Checksum, digest)
		if err != nil {
			return err
		}
		result.Version = step.Version
		result.Applied++
	}

	if version < instanceMigration && result.Version >= instanceMigration {
		result.Instance, err = instance(ctx, tx)
		if err != nil {
			return err
		}
		return result.Instance.Active()
	}
	return nil
}

func inspect(ctx context.Context, tx pgx.Tx, chain []modular.Step) (int, error) {
	var history, foreign bool
	err := tx.QueryRow(ctx, `SELECT
  to_regclass('operations.schema_history') IS NOT NULL,
  EXISTS(SELECT FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='public')
  OR EXISTS(SELECT FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname='public')
  OR EXISTS(SELECT FROM pg_type t JOIN pg_namespace n ON n.oid=t.typnamespace WHERE n.nspname='public')
  OR EXISTS(SELECT FROM pg_namespace WHERE nspname NOT IN ('public','information_schema')
    AND nspname !~ '^pg_' AND to_regclass('operations.schema_history') IS NULL)`).Scan(&history, &foreign)
	if err != nil {
		return 0, err
	}
	if foreign {
		return 0, ErrNotEmpty
	}
	if !history {
		return 0, nil
	}

	rows, err := tx.Query(ctx, "SELECT version,name,checksum,structure FROM operations.schema_history ORDER BY version")
	if err != nil {
		return 0, errors.Join(ErrDrift, err)
	}
	defer rows.Close()
	var current string
	count := 0
	for rows.Next() {
		var version int
		var name, checksum string
		if err := rows.Scan(&version, &name, &checksum, &current); err != nil {
			return 0, err
		}
		if count >= len(chain) || version != chain[count].Version || name != chain[count].Name || checksum != chain[count].Checksum {
			return 0, ErrDrift
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, ErrDrift
	}
	digest, err := structure(ctx, tx)
	if err != nil {
		return 0, err
	}
	if current != digest {
		return 0, ErrDrift
	}
	return count, nil
}
