package http

import (
	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/usecase"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func machine(name, label, path string) registry.Operation {
	op := registry.Operation{ID: "connectors." + name, Owner: "connectors", Summary: label, Method: "POST", Path: "/api/machines/" + path, Audience: registry.Machine, Permission: "connectors." + name, Status: 200, Retry: "idempotent", MaxBytes: 4096, Errors: []int{404, 409, 503}}
	if path == "library" {
		op.Method = "GET"
		op.Retry = "safe"
		op.MaxBytes = 0
		op.Errors = []int{404}
	}
	return op
}

func machines(r *registry.Registry, s usecase.Service) {
	registry.Handle(r, machine("tools", "查看可用的知识工具", "library"), func(c *registry.Call, _ registry.Empty) (api.Tools, error) {
		v, err := s.Tools(c, c.Machine)
		return v, problem(err)
	})
	registry.Handle(r, machine("search", "在已批准的公开集合中查找资料", "library/search"), func(c *registry.Call, in api.Search) (api.Matches, error) {
		v, err := s.Search(c, c.Machine, in)
		return v, problem(err)
	})
	registry.Handle(r, machine("open", "读取已批准的公开资料版本", "library/open"), func(c *registry.Call, in api.Open) (knowledge.Reading, error) {
		v, err := s.Open(c, c.Machine, in)
		return v, problem(err)
	})
	registry.Handle(r, machine("message", "处理已批准的消息通道查询", "messages"), func(c *registry.Call, in api.Message) (api.Matches, error) {
		v, err := s.Message(c, c.Machine, in)
		return v, problem(err)
	})
}
