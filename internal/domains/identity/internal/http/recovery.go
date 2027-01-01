package http

import (
	"errors"
	"net/netip"
	"sync"
	"time"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

type quota struct {
	mu       sync.Mutex
	minute   int64
	attempts map[netip.Addr]int
}

// Use the direct peer. Arbitrary forwarded headers must not select a
// different quota. The persistent account and destination limits also apply
// when serving through a reverse proxy or multiple application processes.
func (q *quota) allow(peer string) bool {
	return q.allowAt(peer, time.Now().Unix()/60)
}

func (q *quota) allowAt(peer string, minute int64) bool {
	addr, _ := netip.ParseAddrPort(peer)
	ip := addr.Addr().Unmap()
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.minute != minute || q.attempts == nil {
		q.minute = minute
		q.attempts = map[netip.Addr]int{}
	}
	if q.attempts[ip] == 0 && len(q.attempts) >= 4096 {
		return false
	}
	if q.attempts[ip] >= 30 {
		return false
	}
	q.attempts[ip]++
	return true
}

func guard(slots chan struct{}, run func() error) (registry.Empty, error) {
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	default:
		return registry.Empty{}, registry.Busy
	}
	err := run()
	if errors.Is(err, api.ErrLimited) {
		err = registry.Busy
	}
	return registry.Empty{}, err
}

func recovery(r *registry.Registry, s usecase.Recovery) {
	const base = "/api/account/recovery"
	slots := make(chan struct{}, 3)
	public := &quota{}
	op := func(name, label, path string, who registry.Audience) registry.Operation {
		return registry.Operation{ID: "identity." + name, Owner: "identity", Summary: label, Method: "POST", Path: path, Audience: who,
			Permission: "user." + name, Status: 204, Retry: "never", MaxBytes: 2048, Errors: []int{403, 409, 429}}
	}
	registry.Handle(r, registry.Operation{ID: "identity.recoveryStatus", Owner: "identity", Summary: "查看本人找回邮箱状态", Method: "GET", Path: base, Audience: registry.User, Permission: "user.recoveryStatus", Status: 200, Retry: "safe"},
		func(c *registry.Call, _ registry.Empty) (api.RecoveryStatus, error) {
			return s.Status(c, c.Session.Account.Actor)
		})
	registry.Handle(r, op("verifyAddress", "请求邮箱验证", base+"/verify", registry.User), func(c *registry.Call, in api.VerifyAddress) (registry.Empty, error) {
		return guard(slots, func() error { return s.Verify(c, c.Session.Account.Actor, in) })
	})
	registry.Handle(r, op("confirmAddress", "确认本人邮箱", base+"/confirm", registry.User), func(c *registry.Call, in api.ConfirmAddress) (registry.Empty, error) {
		return registry.Empty{}, s.Confirm(c, c.Session.Account.Actor, in)
	})
	registry.Handle(r, op("removeAddress", "移除本人找回邮箱", base+"/remove", registry.User), func(c *registry.Call, in api.RemoveAddress) (registry.Empty, error) {
		return guard(slots, func() error { return s.Remove(c, c.Session.Account.Actor, in) })
	})
	registry.Handle(r, op("recover", "向已验证的邮箱申请找回普通账号", "/api/recovery/request", registry.Guest), func(c *registry.Call, in api.Recover) (registry.Empty, error) {
		if !public.allow(c.Request.RemoteAddr) {
			return registry.Empty{}, registry.Busy
		}
		// Mail delivery is asynchronous. Apply a common timing floor on normal
		// paths, including missing users, throttled accounts and disabled mail.
		wait := time.NewTimer(180 * time.Millisecond)
		defer wait.Stop()
		err := s.Recover(c, in)
		select {
		case <-wait.C:
		case <-c.Done():
			err = c.Err()
		}
		return registry.Empty{}, err
	})
	registry.Handle(r, op("resetPassword", "使用一次性凭证更新普通账号密码", "/api/recovery/reset", registry.Guest), func(c *registry.Call, in api.Reset) (registry.Empty, error) {
		if !public.allow(c.Request.RemoteAddr) {
			return registry.Empty{}, registry.Busy
		}
		return guard(slots, func() error { return s.Reset(c, in) })
	})
}
