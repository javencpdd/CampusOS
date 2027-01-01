package community

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/internal/postgres"
	"github.com/campusos/CampusOS/internal/platform/db"
)

// ArticleOwners resolves the current authors of retained article attachments
// for offline inspection. It must never be used to grant access.
func ArticleOwners(d *db.Database) func(context.Context, []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	return postgres.New(d).ArticleOwners
}
