package community

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

// IndexThreadIDs enumerates only stable IDs. Hidden rows must be visited
// as well so the indexer can remove a formerly visible publication.
func (m *Module) IndexThreadIDs(ctx context.Context, board, after uuid.UUID, limit int) ([]uuid.UUID, error) {
	if !m.database.InTransaction(ctx) || limit < 1 || limit > 100 {
		return nil, api.ErrInvalid
	}
	return m.store.IndexThreadIDs(ctx, board, after, limit)
}

// CampusTexts is an internal, bounded input to indexing and campus search.
// Search requires an active ordinary session in the calling transaction.
func (m *Module) CampusTexts(ctx context.Context, ids []uuid.UUID) ([]api.CampusText, error) {
	if !m.database.InTransaction(ctx) || len(ids) > 100 {
		return nil, api.ErrInvalid
	}
	return m.store.CampusTexts(ctx, ids)
}
