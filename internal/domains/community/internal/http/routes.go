package http

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

type Threads interface {
	EditPost(context.Context, identity.Actor, uuid.UUID, api.EditPost) (api.Reference, error)
	Management
	Discussion
	Boards(context.Context, identity.Actor) (api.BoardList, error)
	List(context.Context, identity.Actor, api.ThreadQuery) (api.ThreadPage, error)
	Get(context.Context, identity.Actor, uuid.UUID) (api.Thread, error)
	CreateThread(context.Context, identity.Actor, api.NewThread) (api.Reference, error)
}

func Register(r *registry.Registry, service Threads) {
	registerManagement(r, service)
	registerDiscussion(r, service)
	registry.Handle(r, registry.Operation{ID: "community.editPost", Owner: "community", Summary: "修改本人的普通帖并检查修订", Method: "PATCH", Path: "/api/threads/{id}", Audience: registry.User, Permission: "thread.edit", Status: 200, Retry: "key", MaxBytes: 128 << 10, Errors: []int{404, 409}},
		func(c *registry.Call, in api.EditPost) (api.Reference, error) {
			id, err := c.PathID("id")
			if err != nil {
				return api.Reference{}, registry.NotFound
			}
			out, err := service.EditPost(c, c.Session.Account.Actor, id, in)
			return out, communityError(err)
		})
	registry.Handle(r, registry.Operation{
		ID: "community.listBoards", Owner: "community", Summary: "列出当前可用版块",
		Method: "GET", Path: "/api/boards", Audience: registry.User, Permission: "board.list",
		Status: 200, Retry: "safe",
	}, boards(service))
	registry.Handle(r, registry.Operation{
		ID: "community.listThreads", Owner: "community", Summary: "按版块翻阅成员可见帖或本人帖子，每页 20 条",
		Method: "GET", Path: "/api/threads", Audience: registry.User, Permission: "thread.list",
		Status: 200, Retry: "safe", Errors: []int{404},
	}, list(service))
	registry.Handle(r, registry.Operation{
		ID: "community.getThread", Owner: "community", Summary: "读取当前用户可见的帖子版本",
		Method: "GET", Path: "/api/threads/{id}", Audience: registry.User, Permission: "thread.read",
		Status: 200, Retry: "safe", Errors: []int{404},
	}, get(service))
	registry.Handle(r, registry.Operation{
		ID: "community.publishThread", Owner: "community", Summary: "向启用的版块发布帖子，重试沿用原 commandId",
		Method: "POST", Path: "/api/threads", Audience: registry.User, Permission: "thread.publish",
		Status: 201, Retry: "key", MaxBytes: 128 << 10, Errors: []int{404, 409},
	}, publish(service))
}
