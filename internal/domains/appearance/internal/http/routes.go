package http

import (
	"errors"

	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/internal/domains/appearance/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func problem(err error) error {
	switch {
	case errors.Is(err, api.ErrConflict):
		return registry.Conflict
	case errors.Is(err, api.ErrInvalid):
		return registry.BadInput
	case errors.Is(err, api.ErrHidden):
		return registry.NotFound
	}
	return err
}
func Register(r *registry.Registry, s usecase.Service) {
	packages(r, s)
	registry.Handle(r, registry.Operation{ID: "appearance.public", Owner: "appearance", Summary: "读取公开站点名称与启用主题", Method: "GET", Path: "/api/appearance", Audience: registry.Guest, Permission: "appearance.read", Status: 200, Retry: "safe"},
		func(c *registry.Call, _ registry.Empty) (api.Catalog, error) { return s.Public(c) })
	registry.Handle(r, registry.Operation{ID: "appearance.manage", Owner: "appearance", Summary: "查看站点外观和全部主题", Method: "GET", Path: "/api/admin/appearance", Audience: registry.Admin, Permission: "appearance.manage", Status: 200, Retry: "safe"},
		func(c *registry.Call, _ registry.Empty) (api.Catalog, error) {
			return s.Manage(c, c.Session.Account.Actor)
		})
	registry.Handle(r, registry.Operation{ID: "appearance.configure", Owner: "appearance", Summary: "设置站点名称和默认主题", Method: "PUT", Path: "/api/admin/appearance", Audience: registry.Admin, Permission: "appearance.manage", Status: 200, Retry: "key", MaxBytes: 2048, Errors: []int{404, 409}},
		func(c *registry.Call, in api.Settings) (api.Reference, error) {
			out, err := s.Configure(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "appearance.publish", Owner: "appearance", Summary: "发布一版主题或停用主题", Method: "POST", Path: "/api/admin/appearance/themes", Audience: registry.Admin, Permission: "appearance.manage", Status: 200, Retry: "key", MaxBytes: 2048, Errors: []int{409}},
		func(c *registry.Call, in api.Publish) (api.Reference, error) {
			out, err := s.Publish(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
}
