package http

import (
	"errors"
	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func personal(r *registry.Registry, s usecase.Service) {
	op := registry.PersonalOperation("knowledge", "personalSearch", "按版块、标签和关键词查询校园帖", "GET", "/campus/posts", identity.CampusRead, 200, 0, "safe")
	registry.Handle(r, op, func(c *registry.Call, in forum.CampusFilter) (forum.PostPage, error) {
		out, err := s.PersonalSearch(c, c.Personal, in)
		switch {
		case errors.Is(err, forum.ErrInvalid):
			return forum.PostPage{}, registry.BadInput
		case errors.Is(err, forum.ErrNotFound):
			return forum.PostPage{}, registry.NotFound
		}
		return out, problem(err)
	})
}
