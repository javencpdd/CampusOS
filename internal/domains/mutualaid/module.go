// Package mutualaid owns the mutualaid lifecycle. The activities flow coordinates
// thread eligibility and business changes in a single transaction.
package mutualaid

import (
	"context"
	_ "embed"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/mutualaid/api"
	"github.com/campusos/CampusOS/internal/domains/mutualaid/internal/domain"
	routes "github.com/campusos/CampusOS/internal/domains/mutualaid/internal/http"
	"github.com/campusos/CampusOS/internal/domains/mutualaid/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/mutualaid/internal/usecase"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Module struct{ service usecase.Service }

func New(d *db.Database, accounts api.Directory) *Module {
	return &Module{service: usecase.Service{DB: d, Store: postgres.New(d), Accounts: accounts}}
}
func (m *Module) Descriptor() string                            { return descriptor }
func (m *Module) Register(r *registry.Registry, s api.Service)  { routes.Register(r, s) }
func (m *Module) Prepare(in api.Open) (api.Open, string, error) { return domain.Prepare(in) }
func (m *Module) Begin(ctx context.Context, id uuid.UUID, in api.Open) (forum.FeedUpdate, error) {
	return m.service.Begin(ctx, id, in)
}
func (m *Module) Describe(ctx context.Context, a identity.Actor, t forum.Activity) (api.Request, error) {
	return m.service.Describe(ctx, a, t)
}
func (m *Module) Change(ctx context.Context, a identity.Actor, t forum.Activity, in forum.ActivityChange) (forum.FeedUpdate, error) {
	return m.service.Change(ctx, a, t, in)
}

func (m *Module) UpdateTargets(ctx context.Context, keys []forum.NoticeKey) (map[forum.NoticeKey]api.Target, error) {
	return m.service.Store.UpdateTargets(ctx, keys)
}
