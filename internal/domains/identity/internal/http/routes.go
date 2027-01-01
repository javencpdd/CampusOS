package http

import (
	"context"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/middleware"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

type Accounts interface {
	Scope(context.Context, api.Actor) (api.Scope, error)
	ReplaceSession(context.Context, api.Kind, string, string, string) (api.Session, error)
	SignOut(context.Context, api.Kind, string) error
	RegistrationOpen() bool
	SignUp(context.Context, api.SignUp, string) (api.Session, error)
}

type credentials struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func Register(r *registry.Registry, accounts Accounts, mail usecase.Recovery) {
	recovery(r, mail)
	slots := make(chan struct{}, 4)
	for _, scope := range []struct {
		id, path string
		audience registry.Audience
	}{
		{"identity.adminScope", "/api/admin/scope", registry.Admin},
		{"identity.userScope", "/api/scope", registry.User},
	} {
		registry.Handle(r, registry.Operation{
			ID: scope.id, Owner: "identity", Summary: "读取当前账号的管理范围",
			Method: "GET", Path: scope.path, Audience: scope.audience, Permission: "role.self", Status: 200, Retry: "safe",
		}, func(c *registry.Call, _ registry.Empty) (api.Scope, error) {
			return accounts.Scope(c, c.Session.Account.Actor)
		})
	}
	registerSessions(r, accounts, api.User, "", "/api/session", "普通用户", slots)
	registerSessions(r, accounts, api.Admin, "admin", "/api/admin/session", "管理员", make(chan struct{}, 2))
	registry.Handle(r, registry.Operation{
		ID: "identity.registration", Owner: "identity", Summary: "查询普通用户注册是否开放",
		Method: "GET", Path: "/api/registration", Audience: registry.Guest, Permission: "user.registration",
		Status: 200, Retry: "safe",
	}, func(_ *registry.Call, _ registry.Empty) (api.Registration, error) {
		return api.Registration{Open: accounts.RegistrationOpen(), Recovery: mail.Mail.MailEnabled()}, nil
	})
	registry.Handle(r, registry.Operation{
		ID: "identity.signUp", Owner: "identity", Summary: "注册普通账号并创建登录会话",
		Method: "POST", Path: "/api/accounts", Audience: registry.Guest, Permission: "user.signUp",
		Status: 201, Retry: "never", MaxBytes: 2048, Errors: []int{409, 429},
	}, func(c *registry.Call, in api.SignUp) (api.Session, error) {
		if !accounts.RegistrationOpen() {
			return api.Session{}, registry.Forbidden
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			return api.Session{}, registry.Busy
		}
		s, err := accounts.SignUp(c, in, middleware.Token(c.Request, api.User))
		if err != nil {
			return api.Session{}, err
		}
		c.SetSession(api.User, s)
		return s, nil
	})
}

// The installer selects the principal, cookie scope and session routes.
// Neither credentials nor query strings can select an administrator.
func registerSessions(r *registry.Registry, accounts Accounts, kind api.Kind, prefix, path, label string, slots chan struct{}) {
	signIn, getSession, signOut := "signIn", "getSession", "signOut"
	if prefix != "" {
		signIn, getSession, signOut = prefix+"SignIn", prefix+"GetSession", prefix+"SignOut"
	}
	registry.Handle(r, registry.Operation{
		ID: "identity." + signIn, Owner: "identity", Summary: "登录" + label + "账号",
		Method: "POST", Path: path, Audience: registry.Guest, Permission: string(kind) + ".signIn",
		Status: 200, Retry: "never", MaxBytes: 1024, Errors: []int{401, 429},
	}, func(c *registry.Call, in credentials) (api.Session, error) {
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			return api.Session{}, registry.Busy
		}
		s, err := accounts.ReplaceSession(c, kind, in.Login, in.Password, middleware.Token(c.Request, kind))
		if err != nil {
			return api.Session{}, err
		}
		c.SetSession(kind, s)
		return s, nil
	})
	registry.Handle(r, registry.Operation{
		ID: "identity." + getSession, Owner: "identity", Summary: "获取当前" + label + "会话",
		Method: "GET", Path: path, Audience: registry.Audience(kind), Permission: string(kind) + ".self",
		Status: 200, Retry: "safe",
	}, func(c *registry.Call, _ registry.Empty) (api.Session, error) { return c.Session, nil })
	registry.Handle(r, registry.Operation{
		ID: "identity." + signOut, Owner: "identity", Summary: "退出当前" + label + "会话",
		Method: "DELETE", Path: path, Audience: registry.Guest, Permission: string(kind) + ".signOut",
		Status: 204, Retry: "idempotent",
	}, func(c *registry.Call, _ registry.Empty) (registry.Empty, error) {
		if err := accounts.SignOut(c, kind, middleware.Token(c.Request, kind)); err != nil {
			return registry.Empty{}, err
		}
		c.SetSession(kind, api.Session{})
		return registry.Empty{}, nil
	})
}
