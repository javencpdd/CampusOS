package http

import (
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func documentRoutes(r *registry.Registry, s usecase.Service) {
	const chosen = campus + "/documents"
	const single = chosen + "/{id}"
	registry.Handle(r, get("selectedDocuments", "列出自己已选择的检索范围", chosen, registry.User), func(c *registry.Call, _ registry.Empty) (api.Choices, error) {
		v, err := s.Choices(c, c.Session.Account.Actor)
		return v, problem(err)
	})
	registry.Handle(r, get("documentChoice", "查看本人对文档的检索选择", single, registry.User), func(c *registry.Call, _ registry.Empty) (api.DocumentChoice, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.DocumentChoice{}, err
		}
		v, err := s.Choice(c, c.Session.Account.Actor, id)
		return v, problem(err)
	})
	registry.Handle(r, registry.Operation{ID: "knowledge.chooseDocument", Owner: "knowledge", Summary: "选择或撤回本人文档指定版本的本地检索", Method: "PUT", Path: single, Audience: registry.User, Permission: "knowledge.choose", Status: 200, Retry: "key", Errors: []int{404, 409}, MaxBytes: 2048}, byID(s.Choose))
}
