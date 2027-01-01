package http

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

type Discussion interface {
	Reply(context.Context, identity.Actor, uuid.UUID, api.ReplyInput) (api.Reference, error)
	Like(context.Context, identity.Actor, api.LikeInput) (api.Reference, error)
	Discussion(context.Context, identity.Actor, uuid.UUID, api.DiscussionQuery) (api.Discussion, error)
}

func registerDiscussion(r *registry.Registry, s Discussion) {
	registry.Handle(r, registry.Operation{
		ID: "community.discussion", Owner: "community", Summary: "读取成员帖的回复、点赞统计和本人操作版本",
		Method: "GET", Path: "/api/threads/{id}/discussion", Audience: registry.User, Permission: "thread.read", Status: 200, Retry: "safe", Errors: []int{404},
	}, func(c *registry.Call, q api.DiscussionQuery) (api.Discussion, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Discussion{}, err
		}
		out, err := s.Discussion(c, c.Session.Account.Actor, id, q)
		return out, communityError(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "community.reply", Owner: "community", Summary: "回复可见的成员帖",
		Method: "POST", Path: "/api/threads/{id}/replies", Audience: registry.User, Permission: "thread.reply", Status: 201, Retry: "key", MaxBytes: 32 << 10, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.ReplyInput) (api.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Reference{}, err
		}
		out, err := s.Reply(c, c.Session.Account.Actor, id, in)
		return out, communityError(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "community.like", Owner: "community", Summary: "按版本设置帖子或回复的点赞状态",
		Method: "PUT", Path: "/api/likes", Audience: registry.User, Permission: "content.like", Status: 200, Retry: "key", MaxBytes: 2048, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.LikeInput) (api.Reference, error) {
		out, err := s.Like(c, c.Session.Account.Actor, in)
		return out, communityError(err)
	})
}
