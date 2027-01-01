package http

import (
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func RegisterMachine(r *registry.Registry) {
	registry.Handle(r, registry.Operation{ID: "identity.machine", Owner: "identity", Summary: "核实当前机器凭据对应的主体", Path: "/api/machines/identity", Method: "GET",
		Audience: registry.Machine, Permission: "identity.machine", Status: 200, Retry: "safe"}, func(c *registry.Call, _ registry.Empty) (api.Machine, error) {
		return c.Machine, nil
	})
}
