package http

import (
	"context"
	"errors"

	"github.com/google/uuid"

	content "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

type Reviews interface {
	Report(context.Context, identity.Actor, api.Report) (api.Version, error)
	Appeal(context.Context, identity.Actor, uuid.UUID, api.Appeal) (api.Version, error)
	Personal(context.Context, identity.Actor, api.Selection) (api.PersonalPage, error)
	Boards(context.Context, identity.Actor) (content.BoardList, error)
	Queue(context.Context, identity.Actor, api.Selection) (api.Page, error)
	Detail(context.Context, identity.Actor, uuid.UUID) (api.Detail, error)
	Decide(context.Context, identity.Actor, uuid.UUID, api.Decision) (api.Version, error)
}

func result[T any](out T, err error) (T, error) {
	switch {
	case errors.Is(err, api.ErrInvalid):
		return out, registry.BadInput
	case errors.Is(err, api.ErrHidden):
		return out, registry.NotFound
	case errors.Is(err, api.ErrConflict):
		return out, registry.Conflict
	}
	return out, err
}

type ownQuery struct {
	View   string `json:"view,omitempty"`
	Cursor string `json:"cursor,omitempty"`
}
type queueQuery struct {
	BoardID string `json:"boardId"`
	View    string `json:"view,omitempty"`
	Cursor  string `json:"cursor,omitempty"`
}

type Hints interface {
	AdminQueue(context.Context, identity.Actor, api.Selection) (api.AdminPage, error)
	Hints(context.Context, identity.Actor, api.HintRequest) (api.Hints, error)
}

func Register(r *registry.Registry, s Reviews, h Hints) {
	registry.Handle(r, registry.Operation{
		ID: "moderation.report", Owner: "moderation", Summary: "举报可见的成员内容版本",
		Method: "POST", Path: "/api/reports", Audience: registry.User, Permission: "report.create", Status: 201, Retry: "key", MaxBytes: 4096, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.Report) (api.Version, error) {
		return result(s.Report(c, c.Session.Account.Actor, in))
	})
	registry.Handle(r, registry.Operation{
		ID: "moderation.personal", Owner: "moderation", Summary: "查看本人举报或本人内容的处置结果",
		Method: "GET", Path: "/api/my/cases", Audience: registry.User, Permission: "case.self", Status: 200, Retry: "safe",
	}, func(c *registry.Call, q ownQuery) (api.PersonalPage, error) {
		return result(s.Personal(c, c.Session.Account.Actor, api.Selection{View: q.View, Cursor: q.Cursor}))
	})
	registry.Handle(r, registry.Operation{
		ID: "moderation.appeal", Owner: "moderation", Summary: "对本人被撤回的内容提出申诉",
		Method: "POST", Path: "/api/my/cases/{id}/appeals", Audience: registry.User, Permission: "case.appeal", Status: 200, Retry: "key", MaxBytes: 4096, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.Appeal) (api.Version, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Version{}, err
		}
		return result(s.Appeal(c, c.Session.Account.Actor, id, in))
	})
	registry.Handle(r, registry.Operation{
		ID: "moderation.queueHints", Owner: "moderation", Summary: "主动检查当前审核页积压", Method: "POST", Path: "/api/admin/review/queue/hints",
		Audience: registry.Admin, Permission: "review.hints", Status: 200, Retry: "never", MaxBytes: 4096, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.HintRequest) (api.Hints, error) {
		return result(h.Hints(c, c.Session.Account.Actor, in))
	})
	registerReview(r, s, h, "/api/review", "user", registry.User)
	registerReview(r, s, h, "/api/admin/review", "admin", registry.Admin)
}

func registerReview(r *registry.Registry, s Reviews, h Hints, prefix, name string, audience registry.Audience) {
	id := "moderation." + name
	registry.Handle(r, registry.Operation{
		ID: id + "ReviewBoards", Owner: "moderation", Summary: "列出当前获授权且已启用的审核版块",
		Method: "GET", Path: prefix + "/boards", Audience: audience, Permission: "review.boards", Status: 200, Retry: "safe",
	}, func(c *registry.Call, _ registry.Empty) (content.BoardList, error) {
		return result(s.Boards(c, c.Session.Account.Actor))
	})
	queue := registry.Operation{
		ID: id + "ReviewQueue", Owner: "moderation", Summary: "按版块查询待处理或已结案记录",
		Method: "GET", Path: prefix + "/cases", Audience: audience, Permission: "review.list", Status: 200, Retry: "safe", Errors: []int{404},
	}
	if audience == registry.Admin {
		registry.Handle(r, queue, func(c *registry.Call, q queueQuery) (api.AdminPage, error) {
			return result(h.AdminQueue(c, c.Session.Account.Actor, api.Selection(q)))
		})
	} else {
		registry.Handle(r, queue, func(c *registry.Call, q queueQuery) (api.Page, error) {
			return result(s.Queue(c, c.Session.Account.Actor, api.Selection(q)))
		})
	}
	registry.Handle(r, registry.Operation{
		ID: id + "ReviewDetail", Owner: "moderation", Summary: "读取案件、当前可审版本和允许的处置动作",
		Method: "GET", Path: prefix + "/cases/{id}", Audience: audience, Permission: "review.read", Status: 200, Retry: "safe", Errors: []int{404, 409},
	}, func(c *registry.Call, _ registry.Empty) (api.Detail, error) {
		key, err := c.PathID("id")
		if err != nil {
			return api.Detail{}, err
		}
		return result(s.Detail(c, c.Session.Account.Actor, key))
	})
	registry.Handle(r, registry.Operation{
		ID: id + "Decide", Owner: "moderation", Summary: "核对管辖范围、案件与内容版本并处置",
		Method: "POST", Path: prefix + "/cases/{id}/decisions", Audience: audience, Permission: "review.decide", Status: 200, Retry: "key", MaxBytes: 4096, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.Decision) (api.Version, error) {
		key, err := c.PathID("id")
		if err != nil {
			return api.Version{}, err
		}
		return result(s.Decide(c, c.Session.Account.Actor, key, in))
	})
}
