// Package publishing owns immutable article revisions and active business
// references. Community owns visibility, assets owns the original files.
package publishing

import (
	"context"
	_ "embed"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/publishing/api"
	routes "github.com/campusos/CampusOS/internal/domains/publishing/internal/http"
	"github.com/campusos/CampusOS/internal/domains/publishing/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/publishing/internal/usecase"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Module struct{ service usecase.Service }

func New(d *db.Database, accounts api.Accounts, forum api.Community, library api.Library, cases api.Cases, reviews api.Reviews) *Module {
	return &Module{service: usecase.Service{DB: d, Accounts: accounts, Forum: forum, Library: library, Cases: cases, Reviews: reviews, Store: postgres.New(d)}}
}
func (m *Module) Descriptor() string            { return descriptor }
func (m *Module) Register(r *registry.Registry) { routes.Register(r, m.service) }
func (m *Module) Open(ctx context.Context, a identity.Actor, ref api.Version, fileID uuid.UUID) (assets.Opened, error) {
	return m.service.Open(ctx, a, usecase.Source{ID: ref.ID, Revision: ref.Revision}, fileID)
}
