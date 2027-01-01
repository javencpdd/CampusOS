package identity

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/usecase"
)

func (m *Module) BootstrapAdmin(ctx context.Context, in api.SignUp) (api.Account, error) {
	return usecase.BootstrapAdmin(ctx, m.database, m.store, in)
}
func (m *Module) Scope(ctx context.Context, actor api.Actor) (api.Scope, error) {
	return usecase.Scope(ctx, m.store, actor)
}
func (m *Module) RequireOwner(ctx context.Context, actor api.Actor) error {
	return usecase.RequireRole(ctx, m.store, actor, uuid.Nil)
}
func (m *Module) RequireReviewer(ctx context.Context, actor api.Actor, board uuid.UUID) error {
	if board == uuid.Nil {
		return api.ErrForbidden
	}
	return usecase.RequireRole(ctx, m.store, actor, board)
}
