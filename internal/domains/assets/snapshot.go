package assets

import (
	"context"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/usecase"
	"github.com/campusos/CampusOS/internal/platform/db"
)

// InspectSnapshot permits an explicitly text-only backup when this
// installation has never allocated storage. No missing file or marker is
// silently recreated on the backup host.
func InspectSnapshot(ctx context.Context, d *db.Database, dir string, sources api.Sources) (api.Inspection, error) {
	if !d.InTransaction(ctx) {
		return api.Inspection{}, api.ErrInvalid
	}
	if dir == "" {
		store := postgres.New(d)
		_, fresh, err := store.Volume(ctx)
		if err != nil || !fresh {
			return api.Inspection{}, api.ErrUnavailable
		}
		return (usecase.Service{DB: d, Store: store}).Differences(ctx, sources)
	}
	return Inspect(ctx, d, dir, false, sources)
}
