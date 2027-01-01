package moderation

import (
	routes "github.com/campusos/CampusOS/internal/domains/moderation/internal/http"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func (m *Module) Register(r *registry.Registry, service routes.Reviews, h routes.Hints) {
	routes.Register(r, service, h)
}
