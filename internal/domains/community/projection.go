package community

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

func (m *Module) CheckBoard(ctx context.Context, id uuid.UUID) error {
	return m.store.CheckBoard(ctx, id)
}
func (m *Module) Project(ctx context.Context, a identity.Actor, in api.Projection) (api.Reference, error) {
	return usecase.Project(ctx, m.database, m.sessions, m.store, a, in)
}
func (m *Module) Edit(ctx context.Context, a identity.Actor, in api.Edit) (api.Reference, error) {
	return usecase.Edit(ctx, m.database, m.sessions, m.store, a, in)
}

func (m *Module) LockOwned(ctx context.Context, a identity.Actor, id uuid.UUID, kind string) error {
	if !m.database.InTransaction(ctx) {
		return api.ErrInvalid
	}
	if err := usecase.RequireUser(ctx, m.sessions, a); err != nil {
		return err
	}
	return m.store.LockOwned(ctx, a.ID, id, kind)
}
