package moderation

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/moderation/api"
)

func (m *Module) InReview(ctx context.Context, id uuid.UUID) (bool, error) {
	if !m.database.InTransaction(ctx) {
		return false, api.ErrInvalid
	}
	return m.store.InReview(ctx, id)
}
