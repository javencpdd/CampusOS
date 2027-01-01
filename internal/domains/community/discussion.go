package community

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

func (m *Module) Reply(ctx context.Context, a identity.Actor, thread uuid.UUID, in api.ReplyInput) (api.Reference, error) {
	return usecase.Reply(ctx, m.database, m.sessions, m.store, a, thread, in)
}
func (m *Module) Like(ctx context.Context, a identity.Actor, in api.LikeInput) (api.Reference, error) {
	return usecase.Like(ctx, m.database, m.sessions, m.store, a, in)
}
func (m *Module) Discussion(ctx context.Context, a identity.Actor, thread uuid.UUID, q api.DiscussionQuery) (api.Discussion, error) {
	return usecase.Discussion(ctx, m.database, m.sessions, m.store, a, thread, q)
}
