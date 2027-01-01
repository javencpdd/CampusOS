// Package connectors composes external protocols with the authority and
// library ports supplied by the application.
package connectors

import (
	"context"
	_ "embed"
	"os"

	"github.com/campusos/CampusOS/internal/connectors/api"
	routes "github.com/campusos/CampusOS/internal/connectors/internal/http"
	"github.com/campusos/CampusOS/internal/connectors/internal/postgres"
	"github.com/campusos/CampusOS/internal/connectors/internal/usecase"
	"github.com/campusos/CampusOS/internal/connectors/mail"
	"github.com/campusos/CampusOS/internal/connectors/webhook"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Module struct{ service usecase.Service }

func New(d *db.Database, accounts api.Accounts, machines api.Machines, library api.Library, raw, relayConfig string) (*Module, error) {
	sender, err := webhook.New(raw, os.LookupEnv)
	if err != nil {
		return nil, err
	}
	relay, err := mail.New(relayConfig, os.LookupEnv)
	if err != nil {
		return nil, err
	}
	return &Module{service: usecase.Service{DB: d, Accounts: accounts, Machines: machines, Library: library, Store: postgres.New(d), Sender: sender, Relay: relay}}, nil
}

func (m *Module) Worker() events.Worker {
	return events.Worker{Database: m.service.DB, Consumer: "connectors", Handle: m.service.Consume}
}

func (m *Module) Dispatch(ctx context.Context) error { return m.service.Dispatch(ctx) }
func (m *Module) Run(ctx context.Context)            { m.service.Run(ctx) }
func (m *Module) Descriptor() string                 { return descriptor }
func (m *Module) Register(r *registry.Registry)      { routes.Register(r, m.service) }
