package assets

import (
	"context"

	api "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/postgres"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

func (m *Module) Operations(ctx context.Context, a identity.Actor) (api.Operations, error) {
	if err := m.service.Sessions.RequireOwner(ctx, a); err != nil {
		return api.Operations{}, err
	}
	out, err := postgres.New(m.service.DB).Operations(ctx)
	out.Enabled = m.service.Files != nil
	out.Available = out.Enabled && m.service.Files.Check() == nil
	return out, err
}
