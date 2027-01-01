// Package extensions wires the management package directory and rule host.
package extensions

import (
	_ "embed"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/extensions/api"
	"github.com/campusos/CampusOS/internal/extensions/catalog"
	"github.com/campusos/CampusOS/internal/extensions/grants"
	"github.com/campusos/CampusOS/internal/extensions/host"
	"github.com/campusos/CampusOS/internal/extensions/install"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Module struct{ install.Service }

func New(database *db.Database, accounts api.Accounts, directory identity.BoardDirectory, keys string) *Module {
	return &Module{install.Service{DB: database, Accounts: accounts, Catalog: catalog.New(database, keys), Grants: grants.Store{DB: database, Directory: directory}}}
}
func (m *Module) Descriptor() string            { return descriptor }
func (m *Module) Register(r *registry.Registry) { host.Register(r, m.Service) }
