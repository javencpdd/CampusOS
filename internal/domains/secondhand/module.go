// Package secondhand owns the secondhand lifecycle. The activities flow coordinates
// thread eligibility and business changes in a single transaction.
package secondhand

import (
	"context"
	_ "embed"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/secondhand/api"
	"github.com/campusos/CampusOS/internal/domains/secondhand/internal/domain"
	routes "github.com/campusos/CampusOS/internal/domains/secondhand/internal/http"
	"github.com/campusos/CampusOS/internal/domains/secondhand/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/secondhand/internal/usecase"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Module struct{ service usecase.Service }

func New(d *db.Database) *Module {
	return &Module{service: usecase.Service{DB: d, Store: postgres.New(d)}}
}
func (m *Module) Descriptor() string                                  { return descriptor }
func (m *Module) Register(r *registry.Registry, s api.Service)        { routes.Register(r, s) }
func (m *Module) Prepare(in api.Publish) (api.Publish, string, error) { return domain.Prepare(in) }
func (m *Module) Begin(ctx context.Context, id uuid.UUID, in api.Publish) (forum.FeedUpdate, error) {
	return m.service.Begin(ctx, id, in)
}
func (m *Module) Describe(ctx context.Context, t forum.Activity) (api.Listing, error) {
	return m.service.Describe(ctx, t)
}
func (m *Module) Change(ctx context.Context, t forum.Activity, in forum.ActivityChange) (forum.FeedUpdate, error) {
	return m.service.Change(ctx, t, in)
}
