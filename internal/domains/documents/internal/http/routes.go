package http

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/documents/api"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/domain"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func problem(err error) error {
	switch {
	case errors.Is(err, api.ErrInvalid):
		return registry.BadInput
	case errors.Is(err, api.ErrHidden):
		return registry.NotFound
	case errors.Is(err, api.ErrDuplicate):
		return registry.Problem{Status: 409, Code: "document_duplicate_file"}
	case errors.Is(err, api.ErrConflict):
		return registry.Conflict
	}
	return err
}

const base = "/api/documents"

func Register(r *registry.Registry, s usecase.Service) {
	personal(r, s)
	registry.Handle(r, registry.Operation{
		ID: "documents.list", Owner: "documents", Summary: "列出本人文档或回收站", Method: "GET", Path: base, Audience: registry.User, Permission: "documents.self", Status: 200, Retry: "safe",
	}, func(c *registry.Call, q api.Query) (api.Page, error) {
		page, err := s.List(c, c.Session.Account.Actor, q)
		return page, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "documents.history", Owner: "documents", Summary: "查看本人文档的文件版本", Method: "GET", Path: base + "/{id}/versions", Audience: registry.User, Permission: "documents.self", Status: 200, Retry: "safe", Errors: []int{404},
	}, func(c *registry.Call, q api.HistoryQuery) (api.History, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.History{}, err
		}
		page, err := s.History(c, c.Session.Account.Actor, id, q)
		return page, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "documents.download", Owner: "documents", Summary: "下载当前文档或指定历史版本的原件", Method: "GET", Path: base + "/{id}/original", Audience: registry.User, Permission: "documents.self", Status: 200, Retry: "safe", Errors: []int{404, 409},
	}, func(c *registry.Call, q api.Download) (registry.Attachment, error) {
		id, err := c.PathID("id")
		if err != nil {
			return registry.Attachment{}, err
		}
		revision, err := domain.Positive(q.Revision)
		if err != nil {
			return registry.Attachment{}, problem(err)
		}
		var version int64
		if q.Version != "" {
			version, err = domain.Positive(q.Version)
			if err != nil {
				return registry.Attachment{}, problem(err)
			}
		}
		f, err := s.Open(c, c.Session.Account.Actor, api.Reference{ID: id, Revision: revision}, version)
		return registry.Attachment{File: f.File, Name: f.Name, Size: f.Size}, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "documents.create", Owner: "documents", Summary: "从本人原件新建个人文档", Method: "POST", Path: base, Audience: registry.User, Permission: "documents.self", Status: 201, Retry: "key", MaxBytes: 2048, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.Create) (api.Reference, error) {
		out, err := s.Create(c, c.Session.Account.Actor, in)
		return out, problem(err)
	})
	change(r, "rename", "修改文档标题", "PUT", "title", s.Rename)
	change(r, "replace", "加入原件并设为当前版本", "POST", "versions", s.Replace)
	change(r, "select", "设定文档当前版本", "PUT", "current", s.Select)
	change(r, "remove", "删除文档的历史版本", "POST", "versions/remove", s.Remove)
	change(r, "trash", "移入文档回收站或还原", "PUT", "trash", s.Trash)
	change(r, "purge", "永久删除回收站文档并解除引用", "POST", "purge", s.Purge)
}

func change[T any](r *registry.Registry, op, summary, method, path string, run func(context.Context, identity.Actor, uuid.UUID, T) (api.Reference, error)) {
	registry.Handle(r, registry.Operation{ID: "documents." + op, Owner: "documents", Summary: summary, Method: method, Path: base + "/{id}/" + path, Audience: registry.User, Permission: "documents.self", Status: 200, Retry: "key", MaxBytes: 2048, Errors: []int{404, 409}}, func(c *registry.Call, in T) (api.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Reference{}, err
		}
		out, err := run(c, c.Session.Account.Actor, id, in)
		return out, problem(err)
	})
}
