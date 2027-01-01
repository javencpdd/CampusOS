// Package space owns optional member profiles and personal preferences.
package space

import (
	_ "embed"

	"github.com/campusos/CampusOS/internal/domains/space/api"
	routes "github.com/campusos/CampusOS/internal/domains/space/internal/http"
	"github.com/campusos/CampusOS/internal/domains/space/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/space/internal/usecase"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Module struct{ service usecase.Service }

func New(d *db.Database, users api.Accounts, library api.Library, styles api.Catalog) *Module {
	return &Module{service: usecase.Service{DB: d, Users: users, Library: library, Catalog: styles, Store: postgres.New(d)}}
}
func (m *Module) Descriptor() string            { return descriptor }
func (m *Module) Register(r *registry.Registry) { routes.Register(r, m.service) }
