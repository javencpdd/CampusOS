package identity

import (
	"context"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/usecase"
)

func (m *Module) SignIn(ctx context.Context, kind api.Kind, login, password string) (api.Session, error) {
	return m.ReplaceSession(ctx, kind, login, password, "")
}

func (m *Module) ReplaceSession(ctx context.Context, kind api.Kind, login, password, previous string) (api.Session, error) {
	return usecase.SignIn(ctx, m.database, m.store, kind, login, password, previous)
}
func (m *Module) Resolve(ctx context.Context, kind api.Kind, token string) (api.Session, error) {
	return usecase.Resolve(ctx, m.store, kind, token)
}
func (m *Module) SignOut(ctx context.Context, kind api.Kind, token string) error {
	return usecase.Revoke(ctx, m.store, kind, token)
}
func (m *Module) CheckSession(ctx context.Context, a api.Actor) error {
	return usecase.Current(ctx, m.store, a)
}
