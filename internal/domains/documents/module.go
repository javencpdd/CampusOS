// Package documents owns private, versioned references to immutable originals.
package documents

import (
	"context"
	_ "embed"
	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/documents/api"
	routes "github.com/campusos/CampusOS/internal/domains/documents/internal/http"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Module struct{ service usecase.Service }

func New(d *db.Database, users api.Accounts, library api.Library) *Module {
	return &Module{service: usecase.Service{DB: d, Users: users, Library: library, Store: postgres.New(d)}}
}

func (m *Module) CheckPersonalTarget(ctx context.Context, a identity.Actor, target uuid.UUID) error {
	return m.service.CheckPersonalTarget(ctx, a, target)
}

func (m *Module) Descriptor() string            { return descriptor }
func (m *Module) Register(r *registry.Registry) { routes.Register(r, m.service) }

// Open permits external workflows to access the current version only.
func (m *Module) Open(ctx context.Context, a identity.Actor, ref api.Reference) (assets.Opened, error) {
	return m.service.Open(ctx, a, ref, 0)
}

func (m *Module) IndexText(ctx context.Context, a identity.Actor, ref api.Reference, full bool) (api.IndexText, error) {
	return m.service.IndexText(ctx, a, ref, full)
}
