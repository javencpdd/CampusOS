package inference

import (
	"context"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	api "github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/postgres"
)

func (m *Module) Operations(ctx context.Context, a identity.Actor) (api.Operations, error) {
	if err := m.service.Accounts.RequireOwner(ctx, a); err != nil {
		return api.Operations{}, err
	}
	return postgres.New(m.service.DB).Operations(ctx)
}
