package identity

import (
	"context"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/usecase"
)

func (m *Module) SetRole(ctx context.Context, boards api.BoardDirectory, actor api.Actor, input api.RoleChange) (api.RoleVersion, error) {
	return usecase.SetRole(ctx, m.database, m.store, boards, actor, input)
}
func (m *Module) Bindings(ctx context.Context, actor api.Actor) (api.Bindings, error) {
	return usecase.Bindings(ctx, m.database, m.store, actor)
}
func (m *Module) ProvisionAdmin(ctx context.Context, actor api.Actor, input api.SignUp) (api.Account, error) {
	return usecase.ProvisionAdmin(ctx, m.database, m.store, actor, input)
}
