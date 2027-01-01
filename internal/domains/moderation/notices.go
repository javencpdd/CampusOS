package moderation

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/moderation/api"
)

func (m *Module) NoticeRecipients(ctx context.Context, id uuid.UUID, revision int64) (api.Recipients, error) {
	return m.store.NoticeRecipients(ctx, id, revision)
}
func (m *Module) Outcomes(ctx context.Context, viewer uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]api.Outcome, error) {
	return m.store.Outcomes(ctx, viewer, ids)
}
