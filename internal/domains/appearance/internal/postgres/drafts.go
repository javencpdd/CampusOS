package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/sdk/theme"
)

func (s *Store) Draft(ctx context.Context, actor uuid.UUID) (api.Draft, error) {
	var edit api.Edit
	out := api.Draft{Entries: []api.Edit{}}
	var document *theme.Pack
	err := s.db.SQL(ctx).QueryRow(ctx, `SELECT revision,COALESCE(theme_id::text,''),base_revision,document
 FROM appearance.drafts WHERE owner_id=$1`, actor).Scan(&out.Revision, &edit.ThemeID, &edit.BaseRevision, &document)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err == nil && document != nil {
		edit.Pack = *document
		out.Entries = append(out.Entries, edit)
	}
	return out, err
}

func (s *Store) SaveDraft(ctx context.Context, actor, id uuid.UUID, in api.SaveDraft) (api.Reference, error) {
	if id != uuid.Nil {
		current, err := s.lockPackage(ctx, id, in.BaseRevision)
		if err != nil {
			return api.Reference{}, err
		}
		if current.removed || current.target != in.Pack.Target || current.slug != in.Pack.ID {
			return api.Reference{}, api.ErrConflict
		}
	}
	var ref api.Reference
	var err error
	if in.ExpectedRevision == 0 {
		err = s.db.SQL(ctx).QueryRow(ctx, `INSERT INTO appearance.drafts(owner_id,theme_id,base_revision,revision,document)
   VALUES($1,NULLIF($2,'')::uuid,$3,1,$4) ON CONFLICT(owner_id) DO NOTHING RETURNING id,revision`,
			actor, in.ThemeID, in.BaseRevision, in.Pack).Scan(&ref.ID, &ref.Revision)
	} else {
		err = s.db.SQL(ctx).QueryRow(ctx, `UPDATE appearance.drafts SET theme_id=NULLIF($2,'')::uuid,base_revision=$3,document=$4,
   revision=revision+1,updated_at=clock_timestamp() WHERE owner_id=$1 AND revision=$5 RETURNING id,revision`,
			actor, in.ThemeID, in.BaseRevision, in.Pack, in.ExpectedRevision).Scan(&ref.ID, &ref.Revision)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, api.ErrConflict
	}
	return ref, err
}

// Keep the sequence after clearing so that an old editor cannot replace a
// newly created draft using a previously valid revision.
func (s *Store) ClearDraft(ctx context.Context, actor uuid.UUID, revision int64) (api.Reference, error) {
	var ref api.Reference
	err := s.db.SQL(ctx).QueryRow(ctx, `UPDATE appearance.drafts SET revision=revision+1,
 theme_id=NULL,base_revision=0,document=NULL,updated_at=clock_timestamp()
 WHERE owner_id=$1 AND revision=$2 AND document IS NOT NULL RETURNING id,revision`, actor, revision).Scan(&ref.ID, &ref.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Reference{}, api.ErrConflict
	}
	return ref, err
}
