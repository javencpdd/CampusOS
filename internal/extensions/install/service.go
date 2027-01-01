// Package install controls signed management packages and their lifecycle.
package install

import (
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	contract "github.com/campusos/CampusOS/contracts/events"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/extensions/api"
	"github.com/campusos/CampusOS/internal/extensions/catalog"
	"github.com/campusos/CampusOS/internal/extensions/grants"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Service struct {
	DB       *db.Database
	Accounts api.Accounts
	Catalog  catalog.Store
	Grants   grants.Store
}

// Serialize the bounded directory's management mutations, including trust
// reconciliation. Rule evaluation does not take the directory lock.
func (s Service) lock(ctx context.Context) error {
	_, err := s.DB.SQL(ctx).Exec(ctx, "SELECT pg_advisory_xact_lock(178260,350)")
	return err
}
func (s Service) command(ctx context.Context, a identity.Actor, id uuid.UUID, op string, name contract.Name, input any, apply commands.Apply) (api.Reference, error) {
	if !a.Is(identity.Admin) {
		return api.Reference{}, identity.ErrForbidden
	}
	if id == uuid.Nil {
		return api.Reference{}, api.ErrInvalid
	}
	key := commands.Key{ID: id, Operation: "extensions.admin." + op, Actor: audit.Actor{Kind: "admin", ID: a.ID}}
	r, err := commands.Execute(ctx, s.DB, key, input, name, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		return s.lock(ctx)
	}, apply)
	var pg *pgconn.PgError
	if errors.Is(err, commands.ErrConflict) || (errors.As(err, &pg) && pg.Code == "23505") {
		err = api.ErrConflict
	}
	return api.Reference(r), err
}

func (s Service) Add(ctx context.Context, a identity.Actor, in api.Add) (api.Reference, error) {
	return s.command(ctx, a, in.CommandID, "add", contract.ExtensionsPackageAdded, in, func(ctx context.Context) (commands.Result, error) {
		return s.Catalog.Add(ctx, in.Bundle)
	})
}

func (s Service) Clear(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Action) (api.Reference, error) {
	return s.command(ctx, a, in.CommandID, "clear", contract.ExtensionsPackageCleared, struct {
		ID    uuid.UUID
		Input api.Action
	}{id, in}, func(ctx context.Context) (commands.Result, error) {
		return s.Catalog.Clear(ctx, id, in.ExpectedRevision)
	})
}

func (s Service) candidate(ctx context.Context, in api.Candidate) (api.Package, error) {
	p, err := s.Catalog.Open(ctx, in.PackageID)
	if err != nil {
		return p, err
	}
	if !p.Trusted {
		return p, api.ErrSignature
	}
	if p.Digest != in.Digest {
		return p, api.ErrConflict
	}
	return p, nil
}

func (s Service) Create(ctx context.Context, a identity.Actor, in api.Create) (api.Reference, error) {
	return s.command(ctx, a, in.CommandID, "install", contract.ExtensionsInstallationCreated, in, func(ctx context.Context) (commands.Result, error) {
		var r commands.Result
		label := strings.TrimSpace(in.Label)
		if label == "" || utf8.RuneCountInString(label) > 64 || strings.IndexFunc(label, unicode.IsControl) >= 0 {
			return r, api.ErrInvalid
		}
		if _, err := s.candidate(ctx, in.Candidate); err != nil {
			return r, err
		}
		tx := s.DB.SQL(ctx)
		var full bool
		if err := tx.QueryRow(ctx, `SELECT count(*)>=32 FROM extensions.admin_installations WHERE status<>'removed'`).Scan(&full); err != nil {
			return r, err
		}
		if full {
			return r, api.ErrLimit
		}
		err := tx.QueryRow(ctx, `INSERT INTO extensions.admin_installations(label,package_id) VALUES ($1,$2) RETURNING id,revision`, label, in.PackageID).Scan(&r.ID, &r.Revision)
		return r, err
	})
}
