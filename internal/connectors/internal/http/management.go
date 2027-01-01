package http

import (
	"context"
	"errors"

	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/usecase"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func problem(err error) error {
	switch {
	case errors.Is(err, api.ErrInvalid), errors.Is(err, knowledge.ErrInvalid):
		return registry.BadInput
	case errors.Is(err, api.ErrConflict):
		return registry.Conflict
	case errors.Is(err, knowledge.ErrHidden):
		return registry.NotFound
	case errors.Is(err, context.DeadlineExceeded):
		return registry.Unavailable
	}
	return err
}

const admin = "/api/admin/connectors"

func manage(name, summary, method, path string) registry.Operation {
	op := registry.Operation{ID: "connectors." + name, Owner: "connectors", Summary: summary, Method: method, Path: admin + path, Audience: registry.Admin, Permission: "connectors.manage", Status: 200, Retry: "safe"}
	if method != "GET" {
		op.MaxBytes = 4096
		op.Retry = "key"
		op.Errors = []int{404, 409}
	}
	return op
}

func Register(r *registry.Registry, s usecase.Service) {
	machines(r, s)
	webhooks(r, s)
	mail(r, s)
	registry.Handle(r, manage("directory", "查看机器与公开集合绑定", "GET", ""), func(c *registry.Call, _ registry.Empty) (api.Directory, error) {
		return s.Directory(c, c.Session.Account.Actor)
	})
	registry.Handle(r, manage("setBinding", "批准机器访问指定版本的公开集合", "PUT", "/bindings"), func(c *registry.Call, in api.SetBinding) (api.Reference, error) {
		v, err := s.SetBinding(c, c.Session.Account.Actor, in)
		return v, problem(err)
	})
	registry.Handle(r, manage("disableBinding", "停用指定的机器绑定", "POST", "/bindings/{id}/disable"), func(c *registry.Call, in api.Change) (api.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Reference{}, err
		}
		v, err := s.Disable(c, c.Session.Account.Actor, id, in)
		return v, problem(err)
	})
	registry.Handle(r, manage("receipts", "查看机器访问回执", "GET", "/receipts"), func(c *registry.Call, in api.Records) (api.Page, error) {
		v, err := s.Records(c, c.Session.Account.Actor, in)
		return v, problem(err)
	})
}
