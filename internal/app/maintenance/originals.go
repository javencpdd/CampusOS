// Package maintenance wires the domain callbacks used by offline commands.
// It has no listeners, worker pools or service initialization side effects.
package maintenance

import (
	"context"

	"github.com/campusos/CampusOS/internal/domains/assets"
	api "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/community"
	"github.com/campusos/CampusOS/internal/domains/documents"
	"github.com/campusos/CampusOS/internal/domains/publishing"
	"github.com/campusos/CampusOS/internal/domains/space"
	"github.com/campusos/CampusOS/internal/platform/db"
)

func sources(d *db.Database) api.Sources {
	return api.Sources{
		"documents":  documents.AssetReferences(d),
		"publishing": publishing.AssetReferences(d, community.ArticleOwners(d)),
		"space":      space.AssetReferences(d),
	}
}

func Inspect(ctx context.Context, d *db.Database, dir string, record bool) (api.Inspection, error) {
	return assets.Inspect(ctx, d, dir, record, sources(d))
}

func InspectSnapshot(ctx context.Context, d *db.Database, dir string) (api.Inspection, error) {
	return assets.InspectSnapshot(ctx, d, dir, sources(d))
}
