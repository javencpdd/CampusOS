// Package knowledge owns official material, visibility and local retrieval.
package knowledge

import (
	"context"
	_ "embed"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	routes "github.com/campusos/CampusOS/internal/domains/knowledge/internal/http"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/private"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/usecase"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Module struct{ service usecase.Service }

func New(d *db.Database, accounts api.Accounts, forum api.Forum, documents api.Documents) *Module {
	return &Module{service: usecase.Service{DB: d, Accounts: accounts, Forum: forum,
		Documents: documents, Filters: private.New(), Store: postgres.New(d)}}
}

func (m *Module) Descriptor() string { return descriptor }
func (m *Module) Register(r *registry.Registry) {
	routes.Register(r, m.service)
}

func (m *Module) Expire(ctx context.Context) { m.service.Filters.Run(ctx) }

func (m *Module) Worker() events.Worker {
	return events.Worker{Database: m.service.DB, Consumer: "knowledge", Handle: m.service.Consume}
}
