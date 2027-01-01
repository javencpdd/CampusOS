package knowledge

import (
	"context"

	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/postgres"
	"github.com/campusos/CampusOS/internal/platform/db"
)

// Quarantine is an offline restore step. It never starts a runtime worker.
func Quarantine(ctx context.Context, m *db.Maintenance) error {
	return postgres.Quarantine(ctx, m)
}
