// Package catalog binds immutable signed content to a publisher, ID and version.
package catalog

import (
	"context"
	"crypto/ed25519"
	"errors"
	"maps"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/extensions/api"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
)

type Store struct {
	database *db.Database
	keys     map[string]ed25519.PublicKey
	invalid  bool
}

func New(d *db.Database, config string) Store {
	keys, err := sdk.Trust(config)
	return Store{d, keys, err != nil}
}

const fields = `id,revision,publisher,plugin,version,capability,digest,created_at,content`

func (s Store) scan(row pgx.Row) (api.Package, error) {
	var p api.Package
	var content []byte
	err := row.Scan(&p.ID, &p.Revision, &p.Publisher, &p.Plugin, &p.Version, &p.Capability, &p.Digest, &p.CreatedAt, &content)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, api.ErrHidden
	}
	if err != nil {
		return p, err
	}
	p.Rules = []sdk.Rule{}
	v, err := sdk.Verify(content, s.keys)
	m := v.Manifest
	if err == nil && v.Digest == p.Digest && m.Publisher == p.Publisher && m.ID == p.Plugin && m.Version == p.Version && m.Capability == p.Capability {
		p.Trusted = true
		p.HostAPI = m.HostAPI
		p.Rules = m.Rules
	}
	return p, nil
}

func (s Store) Open(ctx context.Context, id uuid.UUID) (api.Package, error) {
	return s.scan(s.database.SQL(ctx).QueryRow(ctx, `SELECT `+fields+` FROM extensions.admin_packages WHERE id=$1 AND content IS NOT NULL FOR SHARE`, id))
}
func (s Store) List(ctx context.Context, dir *api.Directory) error {
	dir.Publishers = append([]string{}, slices.Sorted(maps.Keys(s.keys))...)
	dir.InvalidTrust = s.invalid
	rows, err := s.database.SQL(ctx).Query(ctx, `SELECT `+fields+` FROM extensions.admin_packages WHERE content IS NOT NULL ORDER BY created_at DESC,id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := s.scan(rows)
		if err != nil {
			return err
		}
		dir.Packages = append(dir.Packages, p)
	}
	return rows.Err()
}

func (s Store) Add(ctx context.Context, bundle string) (commands.Result, error) {
	var r commands.Result
	v, err := sdk.Verify([]byte(bundle), s.keys)
	if errors.Is(err, sdk.ErrSignature) {
		return r, api.ErrSignature
	}
	if err != nil {
		return r, api.ErrCandidate
	}
	m := v.Manifest
	tx := s.database.SQL(ctx)
	var digest string
	var live bool
	err = tx.QueryRow(ctx, `SELECT id,revision,digest,content IS NOT NULL FROM extensions.admin_packages
 WHERE publisher=$1 AND plugin=$2 AND version=$3 FOR UPDATE`, m.Publisher, m.ID, m.Version).Scan(&r.ID, &r.Revision, &digest, &live)
	exists := err == nil
	if exists && digest != v.Digest {
		return r, api.ErrConflict
	}
	if !exists && !errors.Is(err, pgx.ErrNoRows) {
		return r, err
	}
	if live {
		p, err := s.Open(ctx, r.ID)
		if err != nil {
			return r, err
		}
		if !p.Trusted {
			return r, api.ErrSignature
		}
		return r, commands.ErrUnchanged
	}
	var full bool
	if err = tx.QueryRow(ctx, `SELECT count(*)>=64 FROM extensions.admin_packages WHERE content IS NOT NULL`).Scan(&full); err != nil {
		return r, err
	}
	if full {
		return r, api.ErrLimit
	}
	if exists {
		err = tx.QueryRow(ctx, `UPDATE extensions.admin_packages SET content=$2,revision=revision+1 WHERE id=$1 RETURNING revision`, r.ID, []byte(bundle)).Scan(&r.Revision)
	} else {
		err = tx.QueryRow(ctx, `INSERT INTO extensions.admin_packages(publisher,plugin,version,capability,digest,content) VALUES($1,$2,$3,$4,$5,$6) RETURNING id,revision`, m.Publisher, m.ID, m.Version, m.Capability, v.Digest, []byte(bundle)).Scan(&r.ID, &r.Revision)
	}
	return r, err
}

// Clear preserves the version fingerprint even when no package bytes remain.
func (s Store) Clear(ctx context.Context, id uuid.UUID, expected int64) (commands.Result, error) {
	r := commands.Result{ID: id}
	err := s.database.SQL(ctx).QueryRow(ctx, `UPDATE extensions.admin_packages p SET content=NULL,revision=revision+1
 WHERE id=$1 AND revision=$2 AND content IS NOT NULL AND NOT EXISTS (
 SELECT FROM extensions.admin_installations i WHERE i.package_id=p.id AND i.status<>'removed')
 RETURNING revision`, id, expected).Scan(&r.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, api.ErrConflict
	}
	return r, err
}
