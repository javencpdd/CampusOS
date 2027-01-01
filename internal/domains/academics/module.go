// Package academics owns institutional calendars and private timetables.
package academics

import (
	_ "embed"
	"time"

	"github.com/campusos/CampusOS/internal/domains/academics/api"
	routes "github.com/campusos/CampusOS/internal/domains/academics/internal/http"
	"github.com/campusos/CampusOS/internal/domains/academics/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/academics/internal/usecase"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Module struct{ service usecase.Service }

func New(d *db.Database, users api.Accounts) *Module {
	return &Module{service: usecase.Service{DB: d, Accounts: users, Store: postgres.New(d), Now: time.Now}}
}
func (m *Module) Descriptor() string            { return descriptor }
func (m *Module) Register(r *registry.Registry) { routes.Register(r, m.service) }
