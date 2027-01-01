package http

import (
	"errors"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/mutualaid/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func problem(err error) error {
	switch {
	case errors.Is(err, forum.ErrInvalid):
		return registry.BadInput
	case errors.Is(err, forum.ErrNotFound):
		return registry.NotFound
	case errors.Is(err, forum.ErrConflict):
		return registry.Conflict
	}
	return err
}

func Register(r *registry.Registry, s api.Service) {
	registry.Handle(r, registry.Operation{
		ID: "mutualaid.open", Owner: "mutualaid", Summary: "发布互助事项及成员可见的帖子",
		Method: "POST", Path: "/api/mutualaid/requests", Audience: registry.User, Permission: "thread.publish",
		Status: 201, Retry: "key", MaxBytes: 128 << 10, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.Open) (forum.Reference, error) {
		out, err := s.OpenRequest(c, c.Session.Account.Actor, in)
		return out, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "mutualaid.read", Owner: "mutualaid", Summary: "查询互助事项的当前状态和可用操作",
		Method: "GET", Path: "/api/mutualaid/requests/{id}", Audience: registry.User, Permission: "thread.read",
		Status: 200, Retry: "safe", Errors: []int{404, 409},
	}, func(c *registry.Call, _ registry.Empty) (api.Request, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Request{}, err
		}
		out, err := s.ReadRequest(c, c.Session.Account.Actor, id)
		return out, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "mutualaid.change", Owner: "mutualaid", Summary: "按业务版本和帖子版本变更互助事项状态",
		Method: "POST", Path: "/api/mutualaid/requests/{id}/actions", Audience: registry.User, Permission: "mutualaid.change",
		Status: 200, Retry: "key", MaxBytes: 2048, Errors: []int{404, 409},
	}, func(c *registry.Call, in forum.ActivityChange) (forum.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return forum.Reference{}, err
		}
		out, err := s.ChangeRequest(c, c.Session.Account.Actor, id, in)
		return out, problem(err)
	})
}
