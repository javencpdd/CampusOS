package http

import (
	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/internal/domains/appearance/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
	"github.com/campusos/CampusOS/sdk/theme"
)

func packages(r *registry.Registry, s usecase.Service) {
	registry.Handle(r, registry.Operation{ID: "appearance.published", Owner: "appearance", Summary: "读取当前启用的用户端或空间风格", Method: "GET", Path: "/api/appearance/edition", Audience: registry.Guest, Permission: "appearance.read", Status: 200, Retry: "safe", Errors: []int{404}},
		func(c *registry.Call, in api.EditionQuery) (theme.Pack, error) {
			out, err := s.Published(c, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "appearance.console", Owner: "appearance", Summary: "读取当前后台风格", Method: "GET", Path: "/api/admin/appearance/console", Audience: registry.Admin, Permission: "appearance.read", Status: 200, Retry: "safe"},
		func(c *registry.Call, _ registry.Empty) (api.Selected, error) {
			out, err := s.Console(c, c.Session.Account.Actor)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "appearance.inspect", Owner: "appearance", Summary: "校验便携风格包", Method: "POST", Path: "/api/admin/appearance/inspect", Audience: registry.Admin, Permission: "appearance.manage", Status: 200, Retry: "safe", MaxBytes: 2 << 20},
		func(c *registry.Call, in api.Inspect) (theme.Pack, error) {
			out, err := s.Inspect(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "appearance.export", Owner: "appearance", Summary: "导出指定修订的风格包", Method: "GET", Path: "/api/admin/appearance/edition", Audience: registry.Admin, Permission: "appearance.manage", Status: 200, Retry: "safe", Errors: []int{404}},
		func(c *registry.Call, in api.EditionQuery) (theme.Pack, error) {
			out, err := s.Export(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "appearance.history", Owner: "appearance", Summary: "按修订号查看风格包历史", Method: "GET", Path: "/api/admin/appearance/history", Audience: registry.Admin, Permission: "appearance.manage", Status: 200, Retry: "safe"},
		func(c *registry.Call, in api.HistoryQuery) (api.History, error) {
			out, err := s.History(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "appearance.draft", Owner: "appearance", Summary: "读取我的风格草稿", Method: "GET", Path: "/api/admin/appearance/draft", Audience: registry.Admin, Permission: "appearance.manage", Status: 200, Retry: "safe"},
		func(c *registry.Call, _ registry.Empty) (api.Draft, error) {
			out, err := s.Draft(c, c.Session.Account.Actor)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "appearance.saveDraft", Owner: "appearance", Summary: "保存我的风格草稿", Method: "PUT", Path: "/api/admin/appearance/draft", Audience: registry.Admin, Permission: "appearance.manage", Status: 200, Retry: "key", MaxBytes: 300 << 10, Errors: []int{404, 409}},
		func(c *registry.Call, in api.SaveDraft) (api.Reference, error) {
			out, err := s.SaveDraft(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "appearance.discard", Owner: "appearance", Summary: "丢弃我的风格草稿", Method: "POST", Path: "/api/admin/appearance/discard", Audience: registry.Admin, Permission: "appearance.manage", Status: 200, Retry: "key", MaxBytes: 2048, Errors: []int{404, 409}},
		func(c *registry.Call, in api.DraftKey) (api.Reference, error) {
			out, err := s.Discard(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "appearance.install", Owner: "appearance", Summary: "安装或更新风格包并发布", Method: "POST", Path: "/api/admin/appearance/packs", Audience: registry.Admin, Permission: "appearance.manage", Status: 200, Retry: "key", MaxBytes: 300 << 10, Errors: []int{404, 409}},
		func(c *registry.Call, in api.Install) (api.Reference, error) {
			out, err := s.Install(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "appearance.change", Owner: "appearance", Summary: "启停、回滚、卸载或恢复风格包", Method: "POST", Path: "/api/admin/appearance/changes", Audience: registry.Admin, Permission: "appearance.manage", Status: 200, Retry: "key", MaxBytes: 2048, Errors: []int{404, 409}},
		func(c *registry.Call, in api.Change) (api.Reference, error) {
			out, err := s.Change(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "appearance.select", Owner: "appearance", Summary: "选择指定目标的默认风格", Method: "PUT", Path: "/api/admin/appearance/default", Audience: registry.Admin, Permission: "appearance.manage", Status: 200, Retry: "key", MaxBytes: 2048, Errors: []int{404, 409}},
		func(c *registry.Call, in api.Select) (api.Reference, error) {
			out, err := s.Select(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
}
