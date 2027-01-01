package http

import (
	"errors"

	"github.com/campusos/CampusOS/internal/domains/notifications/api"
	"github.com/campusos/CampusOS/internal/domains/notifications/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func problem(err error) error {
	switch {
	case errors.Is(err, api.ErrInvalid):
		return registry.BadInput
	case errors.Is(err, api.ErrConflict):
		return registry.Conflict
	case errors.Is(err, api.ErrNotFound):
		return registry.NotFound
	}
	return err
}

func Register(r *registry.Registry, s usecase.Inbox) {
	registry.Handle(r, registry.Operation{
		ID: "notifications.list", Owner: "notifications", Summary: "读取本人仍有权查看的站内通知",
		Method: "GET", Path: "/api/notifications", Audience: registry.User, Permission: "notifications.self", Status: 200, Retry: "safe",
	}, func(c *registry.Call, q api.Query) (api.Page, error) {
		out, err := s.List(c, c.Session.Account.Actor, q)
		return out, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "notifications.markRead", Owner: "notifications", Summary: "把自己的通知标为已读",
		Method: "PUT", Path: "/api/notifications/{id}/read", Audience: registry.User, Permission: "notifications.self", Status: 204, Retry: "idempotent", Errors: []int{404},
	}, func(c *registry.Call, _ registry.Empty) (registry.Empty, error) {
		id, err := c.PathID("id")
		if err != nil {
			return registry.Empty{}, err
		}
		return registry.Empty{}, problem(s.Mark(c, c.Session.Account.Actor, id))
	})
	registry.Handle(r, registry.Operation{
		ID: "notifications.preferences", Owner: "notifications", Summary: "获取自己的通知订阅偏好",
		Method: "GET", Path: "/api/notifications/preferences", Audience: registry.User, Permission: "notifications.self", Status: 200, Retry: "safe",
	}, func(c *registry.Call, _ registry.Empty) (api.Preferences, error) {
		return s.Preferences(c, c.Session.Account.Actor)
	})
	registry.Handle(r, registry.Operation{
		ID: "notifications.updatePreferences", Owner: "notifications", Summary: "设置回复和点赞通知订阅偏好",
		Method: "PUT", Path: "/api/notifications/preferences", Audience: registry.User, Permission: "notifications.self", Status: 200, Retry: "key", Errors: []int{409}, MaxBytes: 1024,
	}, func(c *registry.Call, in api.Update) (api.Preferences, error) {
		out, err := s.Change(c, c.Session.Account.Actor, in)
		return out, problem(err)
	})
}
