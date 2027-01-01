// Package assets owns private original files, quota, and physical references.
package assets

import (
	"context"
	_ "embed"
	"errors"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	routes "github.com/campusos/CampusOS/internal/domains/assets/internal/http"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/objects"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Sessions interface {
	identity.PersonalDownloads
	CheckSession(context.Context, identity.Actor) error
	RequireOwner(context.Context, identity.Actor) error
}

// Inspect checks an existing volume without initializing a missing marker.
// The local operator may explicitly save aggregate results for the admin UI.
func Inspect(ctx context.Context, d *db.Database, dir string, record bool, sources api.Sources) (api.Inspection, error) {
	store := postgres.New(d)
	id, _, err := store.Volume(ctx)
	if err != nil {
		return api.Inspection{}, err
	}
	files, err := objects.Connect(dir, id, false)
	if err != nil {
		return api.Inspection{}, err
	}
	return (usecase.Service{DB: d, Store: store, Files: files}).Inspect(ctx, record, sources)
}

type Volume struct{ files *objects.Volume }
type Module struct{ service usecase.Service }

// Connect is called only at runtime. A text-only instance can start without
// a configured data directory until it first allocates file storage.
func Connect(ctx context.Context, d *db.Database, dir string) (*Volume, error) {
	id, fresh, err := postgres.New(d).Volume(ctx)
	if err != nil {
		return nil, err
	}
	if dir == "" && fresh {
		return nil, nil
	}
	files, err := objects.Connect(dir, id, fresh)
	if err != nil {
		return nil, errors.New("private objects directory unavailable or belongs to another instance, check CAMPUSOS_DATA_DIR and volume marker")
	}
	return &Volume{files: files}, nil
}

func New(d *db.Database, users Sessions, volume *Volume, capacity int64) *Module {
	if capacity == 0 {
		capacity = api.DefaultCapacity
	}
	s := usecase.Service{DB: d, Sessions: users, Store: postgres.New(d), Capacity: capacity}
	if volume != nil {
		s.Files = volume.files
	}
	return &Module{service: s}
}

func (m *Module) Descriptor() string                      { return descriptor }
func (m *Module) Register(r *registry.Registry)           { routes.Register(r, m.service) }
func (m *Module) Run(ctx context.Context)                 { m.service.Run(ctx) }
func (m *Module) Sweep(ctx context.Context) (bool, error) { return m.service.Sweep(ctx) }
func (m *Module) Bind(ctx context.Context, a identity.Actor, b api.Binding, revision int64) (api.Metadata, error) {
	return m.service.Bind(ctx, a, b, revision)
}

func (m *Module) Unbind(ctx context.Context, b api.Binding) error { return m.service.Unbind(ctx, b) }
func (m *Module) OpenBound(ctx context.Context, b api.Binding) (api.Opened, error) {
	return m.service.OpenBound(ctx, b)
}

func (m *Module) Open(ctx context.Context, a identity.Actor, id uuid.UUID) (api.Opened, error) {
	return m.service.Open(ctx, a, id)
}
