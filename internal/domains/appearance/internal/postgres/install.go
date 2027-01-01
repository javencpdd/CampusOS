package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/sdk/theme"
)

type installed struct {
	target, slug     string
	enabled, removed bool
	edition          uuid.UUID
}

func (s *Store) lockPackage(ctx context.Context, id uuid.UUID, expected int64) (installed, error) {
	var p installed
	var revision int64
	// After a lock wait PostgreSQL can recheck the updated theme against
	// the old release snapshot. Lock and compare before reading the release
	// so a stale writer gets a conflict instead of an invisible package.
	sql := s.db.SQL(ctx)
	err := sql.QueryRow(ctx, `SELECT t.revision,p.target,p.slug,p.removed
 FROM appearance.themes t JOIN appearance.packages p ON p.theme_id=t.id
 WHERE t.id=$1 FOR UPDATE OF t,p`, id).Scan(&revision, &p.target, &p.slug, &p.removed)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, api.ErrHidden
	}
	if err != nil {
		return p, err
	}
	if revision != expected {
		return p, api.ErrConflict
	}
	err = sql.QueryRow(ctx, `SELECT enabled,edition_id FROM appearance.releases
 WHERE theme_id=$1 AND revision=$2`, id, revision).Scan(&p.enabled, &p.edition)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, api.ErrHidden
	}
	return p, err
}

// Serialize reservations for the bounded public directory, including restores.
func (s *Store) reserve(ctx context.Context) error {
	sql := s.db.SQL(ctx)
	if _, err := sql.Exec(ctx, "SELECT pg_advisory_xact_lock(178732,1)"); err != nil {
		return err
	}
	var count int
	if err := sql.QueryRow(ctx, "SELECT count(*) FROM appearance.packages WHERE NOT removed").Scan(&count); err != nil {
		return err
	}
	if count >= 64 {
		return api.ErrConflict
	}
	return nil
}

func (s *Store) Install(ctx context.Context, actor, id uuid.UUID, in api.Install) (api.Reference, error) {
	sql := s.db.SQL(ctx)
	p := in.Pack
	code, err := theme.VersionCode(p.Version)
	if err != nil {
		return api.Reference{}, api.ErrInvalid
	}
	action := "update"
	if id == uuid.Nil {
		if err := s.reserve(ctx); err != nil {
			return api.Reference{}, err
		}
		action = "install"
		id = uuid.New()
		if _, err := sql.Exec(ctx, "INSERT INTO appearance.themes(id,revision) VALUES ($1,1)", id); err != nil {
			return api.Reference{}, err
		}
		tag, err := sql.Exec(ctx, `INSERT INTO appearance.packages(theme_id,target,slug) VALUES ($1,$2,$3)
   ON CONFLICT(target,slug) DO NOTHING`, id, p.Target, p.ID)
		if err != nil {
			return api.Reference{}, err
		}
		if tag.RowsAffected() != 1 {
			return api.Reference{}, api.ErrConflict
		}
	} else {
		current, err := s.lockPackage(ctx, id, in.BaseRevision)
		if err != nil {
			return api.Reference{}, err
		}
		if current.removed || current.target != p.Target || current.slug != p.ID {
			return api.Reference{}, api.ErrConflict
		}
		var latest int
		if err := sql.QueryRow(ctx, "SELECT version_code FROM appearance.editions WHERE theme_id=$1 ORDER BY version_code DESC LIMIT 1", id).Scan(&latest); err != nil {
			return api.Reference{}, err
		}
		if code <= latest {
			return api.Reference{}, api.ErrConflict
		}
	}
	if in.DraftRevision > 0 {
		// Publish the current editor (including edits since save) only if its
		// original draft and base release still belong to this command.
		tag, err := sql.Exec(ctx, `UPDATE appearance.drafts SET revision=revision+1,theme_id=NULL,
   base_revision=0,document=NULL,updated_at=clock_timestamp() WHERE owner_id=$1 AND revision=$2
   AND COALESCE(theme_id::text,'')=$3 AND base_revision=$4 AND document->>'id'=$5 AND document->>'target'=$6`,
			actor, in.DraftRevision, in.ThemeID, in.BaseRevision, p.ID, p.Target)
		if err != nil {
			return api.Reference{}, err
		}
		if tag.RowsAffected() != 1 {
			return api.Reference{}, api.ErrConflict
		}
	}
	edition := uuid.New()
	_, err = sql.Exec(ctx, `INSERT INTO appearance.editions(id,theme_id,version,version_code,author,document)
 VALUES($1,$2,$3,$4,$5,$6)`, edition, id, p.Version, code, p.Author, p)
	if err != nil {
		return api.Reference{}, err
	}
	return s.appendRelease(ctx, id, in.BaseRevision, edition, action, true)
}

func (s *Store) appendRelease(ctx context.Context, id uuid.UUID, base int64, edition uuid.UUID, action string, enabled bool) (api.Reference, error) {
	sql := s.db.SQL(ctx)
	if base > 0 {
		tag, err := sql.Exec(ctx, "UPDATE appearance.themes SET revision=revision+1 WHERE id=$1 AND revision=$2", id, base)
		if err != nil {
			return api.Reference{}, err
		}
		if tag.RowsAffected() != 1 {
			return api.Reference{}, api.ErrConflict
		}
	}
	tag, err := sql.Exec(ctx, `INSERT INTO appearance.releases(theme_id,revision,name,accent,corners,enabled,edition_id,action)
 SELECT theme_id,$2,document->>'name',document#>>'{tokens,accent}',
 CASE document#>>'{tokens,corners}' WHEN 'soft' THEN 'soft' ELSE 'compact' END,$3,id,$4
 FROM appearance.editions WHERE id=$1 AND theme_id=$5`, edition, base+1, enabled, action, id)
	if err != nil {
		return api.Reference{}, err
	}
	if tag.RowsAffected() != 1 {
		return api.Reference{}, api.ErrHidden
	}
	return api.Reference{ID: id, Revision: base + 1}, nil
}
