package connectors

import (
	"context"

	api "github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/postgres"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

func (m *Module) Operations(ctx context.Context, a identity.Actor) (api.Operations, error) {
	if err := m.service.Accounts.RequireOwner(ctx, a); err != nil {
		return api.Operations{}, err
	}
	return postgres.New(m.service.DB).Operations(ctx)
}
