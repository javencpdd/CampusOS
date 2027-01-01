// Package inference owns approved model settings and the execution ledger.
package inference

import (
	_ "embed"
	"os"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
	routes "github.com/campusos/CampusOS/internal/domains/inference/internal/http"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/provider"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/usecase"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Module struct{ service usecase.Service }

func New(d *db.Database, accounts api.Accounts, raw string) (*Module, error) {
	catalog, err := provider.New(raw, os.LookupEnv)
	if err != nil {
		catalog = provider.Disabled()
	}
	return &Module{service: usecase.Service{DB: d, Accounts: accounts, Provider: catalog, Store: postgres.New(d)}}, nil
}

func (m *Module) Descriptor() string            { return descriptor }
func (m *Module) Register(r *registry.Registry) { routes.Register(r, m.service) }
