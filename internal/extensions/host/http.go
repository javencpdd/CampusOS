// Package host exposes a closed set of admin operations. Packages cannot
// register routes, assets or arbitrary actions.
package host

import (
	"context"
	"errors"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/extensions/api"
	"github.com/campusos/CampusOS/internal/extensions/install"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func problem(err error) error {
	switch {
	case errors.Is(err, api.ErrInvalid):
		return registry.BadInput
	case errors.Is(err, api.ErrHidden):
		return registry.NotFound
	case errors.Is(err, api.ErrConflict):
		return registry.Conflict
	case errors.Is(err, api.ErrSignature):
		return registry.Problem{Status: 400, Code: "untrusted_extension"}
	case errors.Is(err, api.ErrCandidate):
		return registry.Problem{Status: 400, Code: "incompatible_extension"}
	case errors.Is(err, api.ErrOccupied):
		return registry.Problem{Status: 409, Code: "extension_scope_occupied"}
	case errors.Is(err, api.ErrLimit):
		return registry.Problem{Status: 429, Code: "extension_limit"}
	}
	return err
}

const root = "/api/admin/extensions"
const manage = "extensions.manage"

func Register(r *registry.Registry, s install.Service) {
	registry.Handle(r, registry.Operation{ID: "extensions.directory", Owner: "extensions", Summary: "查看管理包、可用发布者和审批范围", Method: "GET", Path: root, Audience: registry.Admin, Permission: manage, Status: 200, Retry: "safe"},
		func(c *registry.Call, _ registry.Empty) (api.Directory, error) {
			return s.Directory(c, c.Session.Account.Actor)
		})
	registry.Handle(r, registry.Operation{ID: "extensions.addPackage", Owner: "extensions", Summary: "验证并登记管理插件包", Method: "POST", Path: root + "/packages", Audience: registry.Admin, Permission: manage, Status: 201, Retry: "key", MaxBytes: 512 << 10, Errors: []int{409, 429}},
		func(c *registry.Call, in api.Add) (api.Reference, error) {
			out, err := s.Add(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "extensions.install", Owner: "extensions", Summary: "从核验后的摘要创建停用实例", Method: "POST", Path: root + "/installations", Audience: registry.Admin, Permission: manage, Status: 201, Retry: "key", MaxBytes: 2048, Errors: []int{404, 409, 429}},
		func(c *registry.Call, in api.Create) (api.Reference, error) {
			out, err := s.Create(c, c.Session.Account.Actor, in)
			return out, problem(err)
		})
	action(r, "packages", "clear", "清理未安装的管理包", s.Clear)
	action(r, "installations", "approve", "审批当前版本及明确的版块", s.Approve)
	action(r, "installations", "enable", "启用已批准的实例", s.Enable)
	action(r, "installations", "disable", "停用并撤销审批", s.Disable)
	action(r, "installations", "upgrade", "升级并撤销审批", s.Upgrade)
	action(r, "installations", "rollback", "回退至曾经批准的版本并撤销审批", s.Rollback)
	action(r, "installations", "remove", "卸载或清理隔离实例", s.Remove)
}
func action[T any](r *registry.Registry, resource, op, summary string, apply func(context.Context, identity.Actor, uuid.UUID, T) (api.Reference, error)) {
	registry.Handle(r, registry.Operation{ID: "extensions." + op, Owner: "extensions", Summary: summary, Method: "POST", Path: root + "/" + resource + "/{id}/" + op, Audience: registry.Admin, Permission: manage, Status: 200, Retry: "key", MaxBytes: 4096, Errors: []int{404, 409}},
		func(c *registry.Call, in T) (api.Reference, error) {
			id, err := c.PathID("id")
			if err != nil {
				return api.Reference{}, err
			}
			out, err := apply(c, c.Session.Account.Actor, id, in)
			return out, problem(err)
		})
}
