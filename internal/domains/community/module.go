// Package community owns board and thread behavior and database access.
package community

import (
	"context"
	_ "embed"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	routes "github.com/campusos/CampusOS/internal/domains/community/internal/http"
	"github.com/campusos/CampusOS/internal/domains/community/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/community/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Accounts interface {
	identity.PersonalChecker
	DisplayNames(context.Context, []uuid.UUID) (map[uuid.UUID]string, error)
	CheckSession(context.Context, identity.Actor) error
	RequireOwner(context.Context, identity.Actor) error
	RequireReviewer(context.Context, identity.Actor, uuid.UUID) error
}
type Module struct {
	database *db.Database
	store    *postgres.Store
	sessions Accounts
}

func New(database *db.Database, sessions Accounts) *Module {
	return &Module{database: database, store: postgres.New(database), sessions: sessions}
}
func (m *Module) Descriptor() string { return descriptor }

func (m *Module) CreateThread(ctx context.Context, actor identity.Actor, in api.NewThread) (api.Reference, error) {
	return m.writer().Create(ctx, actor, in, false)
}

func (m *Module) writer() usecase.PostWriter {
	return usecase.PostWriter{DB: m.database, Users: m.sessions, Store: m.store}
}
func (m *Module) EditPost(ctx context.Context, a identity.Actor, id uuid.UUID, in api.EditPost) (api.Reference, error) {
	return m.writer().Edit(ctx, a, id, in, false)
}

func (m *Module) Get(ctx context.Context, actor identity.Actor, id uuid.UUID) (api.Thread, error) {
	return usecase.Get(ctx, m.sessions, m.store, actor, id)
}

func (m *Module) Boards(ctx context.Context, actor identity.Actor) (api.BoardList, error) {
	return usecase.Boards(ctx, m.sessions, m.store, actor)
}
func (m *Module) List(ctx context.Context, actor identity.Actor, q api.ThreadQuery) (api.ThreadPage, error) {
	return usecase.List(ctx, m.sessions, m.store, actor, q)
}

func (m *Module) Register(r *registry.Registry) {
	routes.Register(r, m)
	routes.RegisterPersonal(r, m.personal(), m.writer())
}
