package http

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

type Management interface {
	ManagedBoards(context.Context, identity.Actor) (api.Administration, error)
	AddBoard(context.Context, identity.Actor, api.NewBoard) (api.Reference, error)
	EditBoard(context.Context, identity.Actor, uuid.UUID, api.EditBoard) (api.Reference, error)
}

func registerManagement(r *registry.Registry, service Management) {
	registry.Handle(r, registry.Operation{
		ID: "community.managedBoards", Owner: "community", Summary: "查看全部版块的启停状态与编辑版本",
		Method: "GET", Path: "/api/admin/boards", Audience: registry.Admin, Permission: "board.manage", Status: 200, Retry: "safe",
	}, func(c *registry.Call, _ registry.Empty) (api.Administration, error) {
		return service.ManagedBoards(c, c.Session.Account.Actor)
	})
	registry.Handle(r, registry.Operation{
		ID: "community.addBoard", Owner: "community", Summary: "创建已启用的版块",
		Method: "POST", Path: "/api/admin/boards", Audience: registry.Admin, Permission: "board.manage", Status: 201, Retry: "key", MaxBytes: 2048, Errors: []int{409},
	}, func(c *registry.Call, in api.NewBoard) (api.Reference, error) {
		ref, err := service.AddBoard(c, c.Session.Account.Actor, in)
		return ref, communityError(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "community.editBoard", Owner: "community", Summary: "按版本修改版块名称和启停状态",
		Method: "PUT", Path: "/api/admin/boards/{id}", Audience: registry.Admin, Permission: "board.manage", Status: 200, Retry: "key", MaxBytes: 2048, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.EditBoard) (api.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Reference{}, err
		}
		ref, err := service.EditBoard(c, c.Session.Account.Actor, id, in)
		return ref, communityError(err)
	})
}
