package http

import (
	"errors"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func problem(err error) error {
	switch {
	case errors.Is(err, api.ErrInvalid):
		return registry.BadInput
	case errors.Is(err, api.ErrConflict):
		return registry.Conflict
	case errors.Is(err, api.ErrBudget):
		return registry.Problem{Status: 429, Code: "model_budget_exhausted"}
	case errors.Is(err, api.ErrBusy):
		return registry.Problem{Status: 429, Code: "model_busy"}
	case errors.Is(err, api.ErrStopped):
		return registry.Problem{Status: 409, Code: "generation_stopped"}
	case errors.Is(err, api.ErrUnknown):
		return registry.Problem{Status: 503, Code: "generation_unconfirmed"}
	case errors.Is(err, api.ErrProvider):
		return registry.Problem{Status: 503, Code: "model_failed"}
	case errors.Is(err, api.ErrUnavailable):
		return registry.Problem{Status: 503, Code: "model_unavailable"}
	}
	return err
}

const admin = "/api/admin/inference"

func Register(r *registry.Registry, s usecase.Service) {
	get := func(name, label, path string) registry.Operation {
		return registry.Operation{ID: "inference." + name, Owner: "inference", Summary: label, Method: "GET", Path: path, Audience: registry.Admin, Permission: "inference.manage", Status: 200, Retry: "safe"}
	}
	write := func(name, label, path string) registry.Operation {
		op := get(name, label, path)
		op.Method = "PUT"
		op.Retry = "key"
		op.MaxBytes = 4096
		op.Errors = []int{409}
		return op
	}
	registry.Handle(r, get("management", "查看模型目录、当前策略和用量", admin), func(c *registry.Call, _ registry.Empty) (api.Management, error) {
		return s.Management(c, c.Session.Account.Actor)
	})
	registry.Handle(r, write("configure", "批准管理场景的模型和用量上限", admin+"/scenes/{id}"), func(c *registry.Call, in api.Configure) (api.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Reference{}, err
		}
		v, err := s.Configure(c, c.Session.Account.Actor, id, in)
		return v, problem(err)
	})
	registry.Handle(r, get("records", "查看已脱敏的模型运行记录", admin+"/runs"), func(c *registry.Call, in api.Records) (api.Page, error) {
		v, err := s.Records(c, c.Session.Account.Actor, in)
		return v, problem(err)
	})
	reconcile := write("reconcile", "登记未知执行的核对依据和结果", admin+"/runs/{id}/reconcile")
	reconcile.Method = "POST"
	registry.Handle(r, reconcile, func(c *registry.Call, in api.Review) (api.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Reference{}, err
		}
		v, err := s.Review(c, c.Session.Account.Actor, id, in)
		return v, problem(err)
	})
	op := get("trial", "向已批准的模型发送一次手动测试", admin+"/trials")
	op.Method, op.Retry, op.MaxBytes = "POST", "never", 16<<10
	op.Errors = []int{409, 429}
	registry.Handle(r, op, func(c *registry.Call, in api.Trial) (api.Result, error) {
		v, err := s.Trial(c, c.Session.Account.Actor, in)
		return v, problem(err)
	})
}
