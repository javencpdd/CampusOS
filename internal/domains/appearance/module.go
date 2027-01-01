// Package appearance owns site branding and versioned, non-executable themes.
package appearance

import (
	"context"
	_ "embed"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	routes "github.com/campusos/CampusOS/internal/domains/appearance/internal/http"
	"github.com/campusos/CampusOS/internal/domains/appearance/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/appearance/internal/usecase"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Module struct{ service usecase.Service }

func New(d *db.Database, users api.Accounts) *Module {
	return &Module{service: usecase.Service{DB: d, Store: postgres.New(d), Accounts: users}}
}
func (m *Module) Descriptor() string            { return descriptor }
func (m *Module) Register(r *registry.Registry) { routes.Register(r, m.service) }
func (m *Module) RequireActive(ctx context.Context, id uuid.UUID) error {
	return m.service.Store.RequireActive(ctx, id)
}

func (m *Module) RequireSpace(ctx context.Context, id uuid.UUID) error {
	return m.service.Store.RequireTarget(ctx, id, "personal-space")
}
