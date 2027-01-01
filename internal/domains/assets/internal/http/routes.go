package http

import (
	"errors"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func problem(err error) error {
	switch {
	case errors.Is(err, api.ErrInvalid):
		return registry.BadInput
	case errors.Is(err, api.ErrNotFound):
		return registry.NotFound
	case errors.Is(err, api.ErrConflict):
		return registry.Conflict
	case errors.Is(err, api.ErrQuota):
		return registry.Problem{Status: 409, Code: "quota_exhausted"}
	}
	return err
}

func Register(r *registry.Registry, s usecase.Service) {
	personal(r, s)
	registry.Handle(r, registry.Operation{
		ID: "assets.overview", Owner: "assets", Summary: "读取原件用量和最近五次本地对账汇总",
		Method: "GET", Path: "/api/admin/assets", Audience: registry.Admin, Permission: "assets.overview", Status: 200, Retry: "safe",
	}, func(c *registry.Call, _ registry.Empty) (api.Overview, error) {
		return s.Overview(c, c.Session.Account.Actor)
	})
	registry.Handle(r, registry.Operation{
		ID: "assets.library", Owner: "assets", Summary: "查看个人原件和容量",
		Method: "GET", Path: "/api/assets", Audience: registry.User, Permission: "assets.self", Status: 200, Retry: "safe",
	}, func(c *registry.Call, q api.Query) (api.Page, error) {
		out, err := s.List(c, c.Session.Account.Actor, q)
		return out, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "assets.reserve", Owner: "assets", Summary: "为原件预留个人容量",
		Method: "POST", Path: "/api/assets/reservations", Audience: registry.User, Permission: "assets.self", Status: 201, Retry: "key", MaxBytes: 2048, Errors: []int{409},
	}, func(c *registry.Call, in api.Reserve) (api.Version, error) {
		out, err := s.Reserve(c, c.Session.Account.Actor, in)
		return out, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "assets.upload", Owner: "assets", Summary: "上传并确认预留对应的不可变原件",
		Method: "PUT", Path: "/api/assets/{id}/bytes", Audience: registry.User, Permission: "assets.self", Status: 200, Retry: "idempotent", MaxBytes: api.MaxSize, Errors: []int{404, 409},
	}, func(c *registry.Call, in registry.Upload) (api.Version, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Version{}, err
		}
		out, err := s.Upload(c, c.Session.Account.Actor, id, in.Size, in.Reader)
		return out, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "assets.cancel", Owner: "assets", Summary: "取消本人尚未开始写入的预留",
		Method: "DELETE", Path: "/api/assets/{id}/reservation", Audience: registry.User, Permission: "assets.self", Status: 204, Retry: "idempotent", Errors: []int{404, 409},
	}, func(c *registry.Call, _ registry.Empty) (registry.Empty, error) {
		id, err := c.PathID("id")
		if err != nil {
			return registry.Empty{}, err
		}
		return registry.Empty{}, problem(s.Cancel(c, c.Session.Account.Actor, id))
	})
	registry.Handle(r, registry.Operation{
		ID: "assets.download", Owner: "assets", Summary: "下载本人文件库中的可用原件",
		Method: "GET", Path: "/api/assets/{id}/bytes", Audience: registry.User, Permission: "assets.self", Status: 200, Retry: "safe", Errors: []int{404},
	}, func(c *registry.Call, _ registry.Empty) (registry.Attachment, error) {
		id, err := c.PathID("id")
		if err != nil {
			return registry.Attachment{}, err
		}
		file, err := s.Open(c, c.Session.Account.Actor, id)
		return registry.Attachment{Name: file.Name, Size: file.Size, File: file.File}, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "assets.trash", Owner: "assets", Summary: "将个人原件移入回收站或还原",
		Method: "PUT", Path: "/api/assets/{id}/trash", Audience: registry.User, Permission: "assets.self", Status: 200, Retry: "key", MaxBytes: 1024, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.Trash) (api.Version, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Version{}, err
		}
		out, err := s.Trash(c, c.Session.Account.Actor, id, in)
		return out, problem(err)
	})
}
