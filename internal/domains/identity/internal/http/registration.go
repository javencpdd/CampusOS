package http

import (
	"errors"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/middleware"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func registerRegistration(r *registry.Registry, signup usecase.Registration, slots chan struct{}) {
	signup.PasswordSlots = slots
	const settings = "/api/admin/registration"
	registry.Handle(r, registry.Operation{
		ID: "identity.registrationSettings", Owner: "identity", Summary: "查看成员注册方式与邮件服务状态",
		Method: "GET", Path: settings, Audience: registry.Admin, Permission: "owner.registration",
		Status: 200, Retry: "safe",
	}, func(c *registry.Call, _ registry.Empty) (api.RegistrationSettings, error) {
		return signup.Settings(c, c.Session.Account.Actor)
	})
	registry.Handle(r, registry.Operation{
		ID: "identity.configureRegistration", Owner: "identity", Summary: "按修订更新成员注册方式",
		Method: "PUT", Path: settings, Audience: registry.Admin, Permission: "owner.registration",
		Status: 200, Retry: "key", MaxBytes: 1024, Errors: []int{409},
	}, func(c *registry.Call, in api.RegistrationUpdate) (api.RoleVersion, error) {
		return signup.Configure(c, c.Session.Account.Actor, in)
	})
	registry.Handle(r, registry.Operation{
		ID: "identity.registration", Owner: "identity", Summary: "查询普通用户注册是否开放",
		Method: "GET", Path: "/api/registration", Audience: registry.Guest, Permission: "user.registration",
		Status: 200, Retry: "safe",
	}, func(c *registry.Call, _ registry.Empty) (api.Registration, error) {
		return signup.Status(c)
	})
	registrationQuota := &quota{}
	codeSlots := make(chan struct{}, 3)
	registry.Handle(r, registry.Operation{
		ID: "identity.requestRegistrationCode", Owner: "identity", Summary: "向邮箱申请普通账号注册验证码",
		Method: "POST", Path: "/api/registration/code", Audience: registry.Guest, Permission: "user.registrationCode",
		Status: 204, Retry: "never", MaxBytes: 1024, Errors: []int{403, 429},
	}, func(c *registry.Call, in api.RequestRegistrationCode) (registry.Empty, error) {
		if !registrationQuota.allow(c.Request.RemoteAddr) {
			return registry.Empty{}, registry.Busy
		}
		return guard(codeSlots, func() error { return signup.RequestCode(c, in) })
	})
	registry.Handle(r, registry.Operation{
		ID: "identity.signUp", Owner: "identity", Summary: "注册普通账号并创建登录会话",
		Method: "POST", Path: "/api/accounts", Audience: registry.Guest, Permission: "user.signUp",
		Status: 201, Retry: "never", MaxBytes: 2048, Errors: []int{403, 409, 429},
	}, func(c *registry.Call, in api.RegistrationRequest) (api.Session, error) {
		s, err := signup.SignUp(c, in, middleware.Token(c.Request, api.User))
		if errors.Is(err, api.ErrLimited) {
			return api.Session{}, registry.Busy
		}
		if err != nil {
			return api.Session{}, err
		}
		c.SetSession(api.User, s)
		return s, nil
	})
}
