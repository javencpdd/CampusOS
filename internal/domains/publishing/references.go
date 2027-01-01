package publishing

import (
	"context"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/publishing/internal/postgres"
	"github.com/campusos/CampusOS/internal/platform/db"
)

// AssetReferences reads retained originals for the local inspection command.
func AssetReferences(d *db.Database, authors func(context.Context, []uuid.UUID) (map[uuid.UUID]uuid.UUID, error)) assets.ReferencePage {
	return postgres.New(d).AssetReferences(authors)
}
