package http

import (
	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func mail(r *registry.Registry, s usecase.Service) {
	registry.Handle(r, manage("mail", "查看验证邮件投递状态", "GET", "/mail"), func(c *registry.Call, in api.DeliveryQuery) (api.MailQueue, error) {
		v, err := s.MailQueue(c, c.Session.Account.Actor, in)
		return v, problem(err)
	})
	registry.Handle(r, manage("reviewMail", "核对验证邮件投递结果", "PUT", "/mail/{id}"), func(c *registry.Call, in api.Review) (api.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Reference{}, err
		}
		v, err := s.ReviewMail(c, c.Session.Account.Actor, id, in)
		return v, problem(err)
	})
}
