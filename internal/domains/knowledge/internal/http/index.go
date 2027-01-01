package http

import (
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func indexRoutes(r *registry.Registry, s usecase.Service) {
	registry.Handle(r, get("indexStatus", "读取全量重建进度与待处理范围数", admin+"/index", registry.Admin),
		func(c *registry.Call, _ registry.Empty) (api.IndexStatus, error) {
			return s.Status(c, c.Session.Account.Actor)
		})
	registry.Handle(r, registry.Operation{ID: "knowledge.rebuild", Owner: "knowledge", Summary: "申请分批重建官方资料或校园帖索引",
		Method: "POST", Path: admin + "/index", Audience: registry.Admin, Permission: "knowledge.manage", Retry: "key", Status: 201,
		Errors: []int{409}, MaxBytes: 512}, func(c *registry.Call, in api.Rebuild) (api.Reference, error) {
		v, err := s.Rebuild(c, c.Session.Account.Actor, in)
		return v, problem(err)
	})
}
