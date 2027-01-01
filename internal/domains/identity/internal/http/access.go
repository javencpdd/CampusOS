package http

import (
	"context"
	"errors"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

type Administration interface {
	Bindings(context.Context, api.Actor) (api.Bindings, error)
	SetRole(context.Context, api.BoardDirectory, api.Actor, api.RoleChange) (api.RoleVersion, error)
	ProvisionAdmin(context.Context, api.Actor, api.SignUp) (api.Account, error)
}

func RegisterAccess(r *registry.Registry, accounts Administration, boards api.BoardDirectory) {
	slots := make(chan struct{}, 2)
	registry.Handle(r, registry.Operation{
		ID: "identity.provisionAdmin", Owner: "identity", Summary: "创建独立的后台账号，默认无任何版块授权",
		Method: "POST", Path: "/api/admin/accounts", Audience: registry.Admin, Permission: "admin.provision", Status: 201, Retry: "never", MaxBytes: 2048, Errors: []int{409, 429},
	}, func(c *registry.Call, in api.SignUp) (api.Account, error) {
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			return api.Account{}, registry.Busy
		}
		return accounts.ProvisionAdmin(c, c.Session.Account.Actor, in)
	})
	registry.Handle(r, registry.Operation{
		ID: "identity.listRoles", Owner: "identity", Summary: "查看版块授权与当前版本",
		Method: "GET", Path: "/api/admin/roles", Audience: registry.Admin, Permission: "role.manage", Status: 200, Retry: "safe",
	}, func(c *registry.Call, _ registry.Empty) (api.Bindings, error) {
		return accounts.Bindings(c, c.Session.Account.Actor)
	})
	registry.Handle(r, registry.Operation{
		ID: "identity.setRole", Owner: "identity", Summary: "按版块授予或撤销普通版主及后台审核权限",
		Method: "PUT", Path: "/api/admin/roles", Audience: registry.Admin, Permission: "role.manage", Status: 200, Retry: "key", MaxBytes: 2048, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.RoleChange) (api.RoleVersion, error) {
		ref, err := accounts.SetRole(c, boards, c.Session.Account.Actor, in)
		if errors.Is(err, api.ErrUnavailableTarget) {
			return api.RoleVersion{}, registry.NotFound
		}
		return ref, err
	})
}
