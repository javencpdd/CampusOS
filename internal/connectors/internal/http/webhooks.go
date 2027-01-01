package http

import (
	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func webhooks(r *registry.Registry, s usecase.Service) {
	registry.Handle(r, manage("webhooks", "查看可用 Webhook 和订阅", "GET", "/webhooks"), func(c *registry.Call, _ registry.Empty) (api.Webhooks, error) {
		return s.Webhooks(c, c.Session.Account.Actor)
	})
	registry.Handle(r, manage("subscribe", "批准公开集合的发布订阅", "PUT", "/subscriptions"), func(c *registry.Call, in api.Subscribe) (api.Reference, error) {
		v, err := s.Subscribe(c, c.Session.Account.Actor, in)
		return v, problem(err)
	})
	registry.Handle(r, manage("unsubscribe", "停用发布订阅", "POST", "/subscriptions/{id}/disable"), func(c *registry.Call, in api.Change) (api.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Reference{}, err
		}
		v, err := s.Unsubscribe(c, c.Session.Account.Actor, id, in)
		return v, problem(err)
	})
	registry.Handle(r, manage("deliveries", "查看发布投递和尝试记录", "GET", "/deliveries"), func(c *registry.Call, in api.DeliveryQuery) (api.Deliveries, error) {
		v, err := s.Deliveries(c, c.Session.Account.Actor, in)
		return v, problem(err)
	})
	registry.Handle(r, manage("reviewDelivery", "登记接收方核对结果", "PUT", "/deliveries/{id}"), func(c *registry.Call, in api.Review) (api.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Reference{}, err
		}
		v, err := s.Review(c, c.Session.Account.Actor, id, in)
		return v, problem(err)
	})
}
