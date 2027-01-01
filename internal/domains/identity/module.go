// Package identity constructs the account and session services.
package identity

import (
	"context"
	_ "embed"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	routes "github.com/campusos/CampusOS/internal/domains/identity/internal/http"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/usecase"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Policy struct {
	RegistrationClosed bool
}

type Module struct {
	personal usecase.Personal
	store    *postgres.Store
	database *db.Database
	policy   Policy
}

func New(database *db.Database) *Module { return NewWithPolicy(database, Policy{}) }
func NewWithPolicy(database *db.Database, policy Policy) *Module {
	store := postgres.New(database)
	return &Module{store: store, database: database, policy: policy, personal: usecase.Personal{DB: database, Store: store, Slots: make(chan struct{}, 4)}}
}

func (m *Module) RegistrationOpen() bool { return !m.policy.RegistrationClosed }
func (m *Module) SignUp(ctx context.Context, in api.SignUp, previous string) (api.Session, error) {
	if !m.RegistrationOpen() {
		return api.Session{}, api.ErrForbidden
	}
	return usecase.SignUp(ctx, m.database, m.store, in, previous)
}

func (m *Module) Descriptor() string { return descriptor }

// CreateAccount is for trusted provisioning of ordinary accounts only.
func (m *Module) CreateAccount(ctx context.Context, in api.CreateAccount) (api.Account, error) {
	if in.Kind != api.User {
		return api.Account{}, api.ErrForbidden
	}
	return usecase.CreateAccount(ctx, m.store, in)
}

func (m *Module) Register(r *registry.Registry, boards api.BoardDirectory, mail api.Mailer) {
	routes.RegisterMachine(r)
	routes.RegisterPersonal(r, m.personal)
	routes.RegisterAccess(r, m, boards)
	routes.Register(r, m, usecase.Recovery{DB: m.database, Store: m.store, Mail: mail})
}
