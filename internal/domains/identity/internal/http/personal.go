package http

import (
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func personalOp(audience registry.Audience, name, summary, method, path, permission string, status int, limit int64, retry string) registry.Operation {
	return registry.Operation{ID: "identity." + name, Owner: "identity", Summary: summary, Audience: audience, Method: method, Path: path,
		Permission: permission, Retry: retry, Status: status, MaxBytes: limit, Errors: []int{404, 409, 429}}
}

func RegisterPersonal(r *registry.Registry, s usecase.Personal) {
	const base = "/api/account/devices"
	registry.Handle(r, personalOp(registry.User, "devices", "查看本人的已授权设备", "GET", base, "device.list", 200, 0, "safe"),
		func(c *registry.Call, _ registry.Empty) (api.Devices, error) {
			return s.List(c, c.Session.Account.Actor)
		})
	registry.Handle(r, personalOp(registry.User, "issueDevice", "再次验证并签发一次性显示的个人密钥", "POST", base, "device.issue", 201, 24<<10, "never"),
		func(c *registry.Call, in api.IssueDevice) (api.DeviceSecret, error) {
			return s.Issue(c, c.Session.Account.Actor, in)
		})
	registry.Handle(r, personalOp(registry.User, "rotateDevice", "轮换本人的设备密钥并撤销旧授权", "POST", base+"/{id}/rotate", "device.rotate", 200, 2048, "never"),
		func(c *registry.Call, in api.RotateDevice) (api.DeviceSecret, error) {
			id, err := c.PathID("id")
			if err != nil {
				return api.DeviceSecret{}, err
			}
			return s.Rotate(c, c.Session.Account.Actor, id, in)
		})
	registry.Handle(r, personalOp(registry.User, "removeDevice", "撤销本人的指定设备", "DELETE", base+"/{id}", "device.remove", 204, 0, "idempotent"),
		func(c *registry.Call, _ registry.Empty) (registry.Empty, error) {
			id, err := c.PathID("id")
			if err != nil {
				return registry.Empty{}, err
			}
			return registry.Empty{}, s.Remove(c, c.Session.Account.Actor, id)
		})
	registry.Handle(r, personalOp(registry.User, "revokeDevices", "作废本人所有设备和令牌", "POST", base+"/revoke-all", "device.remove", 200, 512, "key"),
		func(c *registry.Call, in api.RevokeAll) (api.RoleVersion, error) {
			return s.RevokeAll(c, c.Session.Account.Actor, in)
		})
	personalCredentials(r, s)
	personalSettings(r, s)
}

func personalCredentials(r *registry.Registry, s usecase.Personal) {
	const prefix = "/api/personal/v1"
	registry.Handle(r, registry.PersonalOperation("identity", "deviceAccess", "换发前核对当前设备的授权上限", "GET", "/device", api.PersonalInspect, 200, 0, "safe"),
		func(c *registry.Call, _ registry.Empty) (api.Authorization, error) {
			return s.DeviceAccess(c, c.Personal)
		})
	registry.Handle(r, personalOp(registry.Personal, "exchangeToken", "使用设备密钥换取短期令牌", "POST", prefix+"/tokens", api.PersonalExchange, 201, 24<<10, "never"),
		func(c *registry.Call, in api.Exchange) (api.AccessToken, error) { return s.Exchange(c, c.Personal, in) })
	registry.Handle(r, personalOp(registry.Personal, "revokeGrant", "撤销当前设备的一项子授权", "DELETE", prefix+"/grants/{grantId}", api.PersonalRevoke, 204, 0, "idempotent"),
		func(c *registry.Call, _ registry.Empty) (registry.Empty, error) {
			id, err := c.PathID("grantId")
			if err != nil {
				return registry.Empty{}, err
			}
			return registry.Empty{}, s.RevokeGrant(c, c.Personal, id)
		})
	registry.Handle(r, personalOp(registry.Personal, "forgetDevice", "用设备密钥解除当前设备", "DELETE", prefix+"/device", api.PersonalForget, 204, 0, "never"),
		func(c *registry.Call, _ registry.Empty) (registry.Empty, error) {
			return registry.Empty{}, s.Forget(c, c.Personal)
		})
	registry.Handle(r, personalOp(registry.Personal, "personalSession", "核对短期令牌范围与接口版本", "GET", prefix+"/session", api.PersonalSession, 200, 0, "safe"),
		func(c *registry.Call, _ registry.Empty) (api.PersonalSessionInfo, error) {
			return s.Session(c, c.Personal)
		})
}

func personalSettings(r *registry.Registry, s usecase.Personal) {
	const base = "/api/admin/personal-access"
	registry.Handle(r, personalOp(registry.Admin, "personalAccess", "查看个人 API 开关和汇总", "GET", base, "owner.personal", 200, 0, "safe"),
		func(c *registry.Call, _ registry.Empty) (api.PersonalSettings, error) {
			return s.Settings(c, c.Session.Account.Actor)
		})
	registry.Handle(r, personalOp(registry.Admin, "configurePersonal", "按修订更新个人 API 策略", "PUT", base, "owner.personal", 200, 2048, "key"),
		func(c *registry.Call, in api.PersonalUpdate) (api.RoleVersion, error) {
			return s.Configure(c, c.Session.Account.Actor, in)
		})
	registry.Handle(r, personalOp(registry.Admin, "emergencyRevoke", "复核所有者凭据并紧急作废成员的设备", "POST", base+"/users/{id}/revoke", "owner.personal", 200, 2048, "never"),
		func(c *registry.Call, in api.EmergencyRevoke) (api.RoleVersion, error) {
			id, err := c.PathID("id")
			if err != nil {
				return api.RoleVersion{}, err
			}
			return s.Emergency(c, c.Session.Account.Actor, id, in)
		})
}
