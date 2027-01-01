package http

import (
	"bytes"
	"errors"
	"io"

	"github.com/campusos/CampusOS/internal/domains/space/api"
	"github.com/campusos/CampusOS/internal/domains/space/internal/domain"
	"github.com/campusos/CampusOS/internal/domains/space/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func problem(err error) error {
	switch {
	case errors.Is(err, api.ErrImage):
		return registry.Problem{Status: 400, Code: "invalid_avatar"}
	case errors.Is(err, api.ErrInvalid):
		return registry.BadInput
	case errors.Is(err, api.ErrConflict):
		return registry.Conflict
	case errors.Is(err, api.ErrHidden):
		return registry.NotFound
	}
	return err
}
func Register(r *registry.Registry, s usecase.Service) {
	personal(r, s)
	registry.Handle(r, registry.Operation{ID: "space.my", Owner: "space", Summary: "获取本人的主页设置", Method: "GET", Path: "/api/space", Audience: registry.User, Permission: "space.self", Status: 200, Retry: "safe"},
		func(c *registry.Call, _ registry.Empty) (api.Settings, error) {
			return s.My(c, c.Session.Account.Actor, c.Session.Account.DisplayName)
		})
	registry.Handle(r, registry.Operation{ID: "space.preference", Owner: "space", Summary: "只获取本人的主题选择", Method: "GET", Path: "/api/space/preference", Audience: registry.User, Permission: "space.self", Status: 200, Retry: "safe"},
		func(c *registry.Call, _ registry.Empty) (api.Preference, error) {
			return s.Preference(c, c.Session.Account.Actor)
		})
	registry.Handle(r, registry.Operation{ID: "space.save", Owner: "space", Summary: "保存主页、空间装扮、可见范围和私人偏好", Method: "PUT", Path: "/api/space", Audience: registry.User, Permission: "space.self", Status: 200, Retry: "key", MaxBytes: 8192, Errors: []int{404, 409}},
		func(c *registry.Call, in api.Save) (api.Reference, error) {
			out, err := s.Save(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "space.profile", Owner: "space", Summary: "读取授权成员主页", Method: "GET", Path: "/api/people/{id}", Audience: registry.User, Permission: "space.read", Status: 200, Retry: "safe", Errors: []int{404}},
		func(c *registry.Call, _ registry.Empty) (api.Profile, error) {
			id, err := c.PathID("id")
			if err != nil {
				return api.Profile{}, err
			}
			out, err := s.Read(c, c.Session.Account.Actor, id)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "space.avatar", Owner: "space", Summary: "按主页版本获取头像缩略图", Method: "GET", Path: "/api/people/{id}/avatar", Audience: registry.User, Permission: "space.read", Status: 200, Retry: "safe", Errors: []int{404, 409}},
		func(c *registry.Call, in api.Check) (registry.Attachment, error) {
			id, err := c.PathID("id")
			if err != nil {
				return registry.Attachment{}, err
			}
			rev, err := domain.Revision(in.Revision)
			if err != nil {
				return registry.Attachment{}, problem(err)
			}
			raw, err := s.Avatar(c, c.Session.Account.Actor, api.Reference{ID: id, Revision: rev})
			if err != nil {
				return registry.Attachment{}, problem(err)
			}
			return registry.Attachment{File: io.NopCloser(bytes.NewReader(raw)), Size: int64(len(raw)), Name: "avatar.png"}, nil
		})
}
