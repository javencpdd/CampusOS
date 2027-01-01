// Package overview composes owner-approved, read-only instance diagnostics.
package overview

import (
	"context"
	_ "embed"

	links "github.com/campusos/CampusOS/internal/connectors/api"
	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	inference "github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

//go:embed module.yaml
var descriptor string

type access interface {
	RequireOwner(context.Context, identity.Actor) error
}

type reader[T any] interface {
	Operations(context.Context, identity.Actor) (T, error)
}

type Module struct {
	database   *db.Database
	users      access
	library    reader[assets.Operations]
	models     reader[inference.Operations]
	connectors reader[links.Operations]
	workers    bool
}

func New(database *db.Database, users access, library reader[assets.Operations], models reader[inference.Operations], connectors reader[links.Operations], workers bool) *Module {
	return &Module{database: database, users: users, library: library, models: models, connectors: connectors, workers: workers}
}

func (m *Module) Descriptor() string { return descriptor }
