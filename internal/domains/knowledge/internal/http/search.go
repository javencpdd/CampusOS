package http

import (
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func searchRoutes(r *registry.Registry, s usecase.Service) {
	for _, route := range []struct {
		prefix     string
		audience   registry.Audience
		find, open string
	}{
		{campus, registry.User, "search", "resolve"},
		{public, registry.Guest, "publicSearch", "publicResolve"},
	} {
		// Keep the search text and citation identifiers out of URLs.
		read := func(id, label, path string) registry.Operation {
			op := get(id, label, route.prefix+path, route.audience)
			op.Method = "POST"
			op.MaxBytes = 4096
			return op
		}
		registry.Handle(r, read(route.find, "检索可读的当前版本", "/search"),
			func(c *registry.Call, in api.Search) (api.Results, error) {
				out, err := s.Search(c, c.Session.Account.Actor, in)
				return out, problem(err)
			})
		registry.Handle(r, read(route.open, "复核并打开指定版本的引用", "/resolve"),
			func(c *registry.Call, in api.Citation) (api.Reading, error) {
				out, err := s.Resolve(c, c.Session.Account.Actor, in)
				return out, problem(err)
			})
	}
}
