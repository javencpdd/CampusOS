package overview

import (
	"context"
	"errors"
	"time"

	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func (m *Module) Register(r *registry.Registry) {
	op := registry.Operation{ID: "operations.overview", Owner: "operations", Summary: "查看实例、队列、文件与请求统计", Method: "GET", Path: "/api/admin/operations", Audience: registry.Admin, Permission: "operations.overview", Status: 200, Retry: "safe", Errors: []int{503}}
	registry.Handle(r, op, func(c *registry.Call, _ registry.Empty) (Summary, error) {
		ctx, cancel := context.WithTimeout(c, 5*time.Second)
		defer cancel()
		v, err := m.read(ctx, c.Session.Account.Actor)
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				return Summary{}, registry.Unavailable
			}
			return Summary{}, err
		}
		v.Requests = r.Metrics()
		return v, nil
	})
}
