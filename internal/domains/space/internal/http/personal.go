package http

import (
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/space/api"
	"github.com/campusos/CampusOS/internal/domains/space/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func personal(r *registry.Registry, s usecase.Service) {
	registry.Handle(r, registry.PersonalOperation("space", "personalProfile", "读取本人的昵称和简介", "GET", "/me/profile", identity.ProfileRead, 200, 0, "safe"),
		func(c *registry.Call, _ registry.Empty) (api.PersonalProfile, error) {
			out, err := s.PersonalProfile(c, c.Personal)
			return out, problem(err)
		})
	registry.Handle(r, registry.PersonalOperation("space", "patchProfile", "按修订更新本人昵称或简介", "PATCH", "/me/profile", identity.ProfileWrite, 200, 8192, "key"),
		func(c *registry.Call, in api.PatchProfile) (api.Reference, error) {
			out, err := s.PatchProfile(c, c.Personal, in)
			return out, problem(err)
		})
}
