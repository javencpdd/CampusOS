package http

import (
	"errors"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/secondhand/api"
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
		ID: "secondhand.publish", Owner: "secondhand", Summary: "发布二手物品及成员可见的帖子",
		Method: "POST", Path: "/api/secondhand/listings", Audience: registry.User, Permission: "thread.publish",
		Status: 201, Retry: "key", MaxBytes: 128 << 10, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.Publish) (forum.Reference, error) {
		out, err := s.PublishListing(c, c.Session.Account.Actor, in)
		return out, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "secondhand.read", Owner: "secondhand", Summary: "查询二手物品的当前状态和可用操作",
		Method: "GET", Path: "/api/secondhand/listings/{id}", Audience: registry.User, Permission: "thread.read",
		Status: 200, Retry: "safe", Errors: []int{404, 409},
	}, func(c *registry.Call, _ registry.Empty) (api.Listing, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Listing{}, err
		}
		out, err := s.ReadListing(c, c.Session.Account.Actor, id)
		return out, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "secondhand.change", Owner: "secondhand", Summary: "按业务版本和帖子版本变更二手物品状态",
		Method: "POST", Path: "/api/secondhand/listings/{id}/actions", Audience: registry.User, Permission: "secondhand.change",
		Status: 200, Retry: "key", MaxBytes: 2048, Errors: []int{404, 409},
	}, func(c *registry.Call, in forum.ActivityChange) (forum.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return forum.Reference{}, err
		}
		out, err := s.ChangeListing(c, c.Session.Account.Actor, id, in)
		return out, problem(err)
	})
}
