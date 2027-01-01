// Package commands serializes equal client keys and commits the business
// mutation, audit, event and small non-sensitive receipt together.
package commands

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/platform/observability/trace"
)

var (
	// ErrUnchanged is returned with a valid resource by an apply function
	// that found an identical immutable object. Record the request and its
	// receipt without manufacturing a second version event.
	ErrUnchanged = errors.New("resource already present")
	ErrConflict  = errors.New("command key already used for different input")
	ErrInvalid   = errors.New("invalid command")
)

type Key struct {
	Actor     audit.Actor
	Operation string
	// Namespace isolates receipts of independently revocable personal grants.
	Namespace uuid.UUID
	ID        uuid.UUID
}
type Result struct {
	ID       uuid.UUID
	Revision int64
}

type Check func(context.Context) error
type Apply func(context.Context) (Result, error)

// Execute must receive a stable wire value for input, excluding ephemeral
// session details. Check current authority even on replay. Exclude business
// preconditions that a successful command itself changes from that check.
func Execute(ctx context.Context, database *db.Database, key Key, input any, name contract.Name, check Check, apply Apply) (Result, error) {
	if key.ID == uuid.Nil || key.Actor.ID == uuid.Nil || (key.Actor.Kind != "user" && key.Actor.Kind != "admin") ||
		key.Operation == "" || !name.Valid() || check == nil || apply == nil {
		return Result{}, ErrInvalid
	}
	operation := key.Operation
	if key.Namespace != uuid.Nil {
		operation += "/grant/" + key.Namespace.String()
	}
	data, err := json.Marshal(input)
	if err != nil {
		return Result{}, err
	}
	digest := sha256.Sum256(data)
	var result Result
	err = database.Within(ctx, func(ctx context.Context) error {
		tx := database.SQL(ctx)
		// Distinct operations and actors may reuse the same UUID. A rare
		// advisory-key collision merely serializes two unrelated transactions;
		// receipt equality always uses all four columns.
		lock := key.Actor.Kind + "/" + key.Actor.ID.String() + "/" + operation + "/" + key.ID.String()
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,178260))", lock); err != nil {
			return err
		}
		if err := check(ctx); err != nil {
			return err
		}
		var recorded []byte
		err := tx.QueryRow(ctx, `SELECT input_digest,resource_id,revision FROM commands.receipts
        WHERE actor_kind=$1 AND actor_id=$2 AND operation=$3 AND command_id=$4`,
			key.Actor.Kind, key.Actor.ID, operation, key.ID).Scan(&recorded, &result.ID, &result.Revision)
		if err == nil {
			if !bytes.Equal(digest[:], recorded) {
				return ErrConflict
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		result, err = apply(ctx)
		unchanged := err == ErrUnchanged
		if err != nil && !unchanged {
			return err
		}
		if result.ID == uuid.Nil || result.Revision < 1 {
			return ErrInvalid
		}
		if err := audit.Record(ctx, tx, key.Actor, key.Operation, result.ID, result.Revision); err != nil {
			return err
		}
		correlation := trace.Correlation(ctx)
		if !unchanged {
			if err := events.Append(ctx, tx, name, result.ID, result.Revision, correlation); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO commands.receipts
        (actor_kind,actor_id,operation,command_id,input_digest,resource_id,revision,correlation_id)
        VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, key.Actor.Kind, key.Actor.ID, operation, key.ID, digest[:], result.ID, result.Revision, correlation)
		return err
	})
	if err != nil {
		return Result{}, err
	}
	return result, nil
}
