package http

import (
	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func RegisterPersonal(r *registry.Registry, read usecase.Personal, writer usecase.PostWriter) {
	get := func(id, summary, path, scope string) registry.Operation {
		return registry.PersonalOperation("community", id, summary, "GET", path, scope, 200, 0, "safe")
	}
	registry.Handle(r, get("personalBoards", "列出授权范围内可用版块", "/boards", identity.PersonalDiscover), func(c *registry.Call, q api.PageQuery) (api.BoardPage, error) {
		out, err := read.Boards(c, c.Personal, q)
		return out, communityError(err)
	})
	registry.Handle(r, get("personalTags", "列出已授权版块中的可见校园标签", "/tags", identity.PersonalDiscover), func(c *registry.Call, q api.TagFilter) (api.TagPage, error) {
		out, err := read.Tags(c, c.Personal, q)
		return out, communityError(err)
	})
	registry.Handle(r, get("personalMine", "列出授权版块中的本人帖子", "/me/posts", identity.MineRead), func(c *registry.Call, q api.PersonalFilter) (api.PostPage, error) {
		out, err := read.List(c, c.Personal, q, identity.MineRead)
		return out, communityError(err)
	})
	detail := func(action string) registry.Handler[registry.Empty, api.PostDetail] {
		return func(c *registry.Call, _ registry.Empty) (api.PostDetail, error) {
			id, err := c.PathID("id")
			if err != nil {
				return api.PostDetail{}, registry.NotFound
			}
			out, err := read.Detail(c, c.Personal, id, action)
			return out, communityError(err)
		}
	}
	registry.Handle(r, get("personalOwnPost", "读取本人帖子", "/me/posts/{id}", identity.MineRead), detail(identity.MineRead))
	registry.Handle(r, get("personalCampusPost", "读取当前校园流中的帖子", "/campus/posts/{id}", identity.CampusRead), detail(identity.CampusRead))
	registry.Handle(r, registry.PersonalOperation("community", "personalPublish", "在获准版块发布普通帖", "POST", "/me/posts", identity.MineWrite, 201, 128<<10, "key"),
		func(c *registry.Call, in api.PersonalPost) (api.Reference, error) {
			out, err := writer.Create(c, c.Personal, api.NewThread{CommandID: in.CommandID, BoardID: in.BoardID, Title: in.Title, Body: in.Body, Visibility: in.Visibility, Tags: in.Tags}, true)
			return out, communityError(err)
		})
	registry.Handle(r, registry.PersonalOperation("community", "personalEdit", "按修订编辑本人的普通帖", "PATCH", "/me/posts/{id}", identity.MineWrite, 200, 128<<10, "key"),
		func(c *registry.Call, in api.EditPost) (api.Reference, error) {
			id, err := c.PathID("id")
			if err != nil {
				return api.Reference{}, registry.NotFound
			}
			out, err := writer.Edit(c, c.Personal, id, in, true)
			return out, communityError(err)
		})
}
