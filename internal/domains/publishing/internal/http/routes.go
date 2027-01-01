package http

import (
	"errors"

	"github.com/campusos/CampusOS/internal/domains/publishing/api"
	"github.com/campusos/CampusOS/internal/domains/publishing/internal/domain"
	"github.com/campusos/CampusOS/internal/domains/publishing/internal/usecase"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func problem(err error) error {
	switch {
	case errors.Is(err, api.ErrInvalid):
		return registry.BadInput
	case errors.Is(err, api.ErrHidden):
		return registry.NotFound
	case errors.Is(err, api.ErrConflict):
		return registry.Conflict
	}
	return err
}

func Register(r *registry.Registry, s usecase.Service) {
	registry.Handle(r, registry.Operation{
		ID: "publishing.publish", Owner: "publishing", Summary: "发布带格式与附件的帖子",
		Method: "POST", Path: "/api/articles", Audience: registry.User, Permission: "thread.publish", Status: 201, Retry: "key", MaxBytes: 256 << 10, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.Create) (api.Version, error) {
		out, err := s.Create(c, c.Session.Account.Actor, in)
		return out, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "publishing.revise", Owner: "publishing", Summary: "按版本修订本人文章及其附件",
		Method: "PUT", Path: "/api/articles/{id}", Audience: registry.User, Permission: "article.revise", Status: 200, Retry: "key", MaxBytes: 256 << 10, Errors: []int{404, 409},
	}, func(c *registry.Call, in api.Revise) (api.Version, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Version{}, err
		}
		out, err := s.Revise(c, c.Session.Account.Actor, id, in)
		return out, problem(err)
	})
	reads(r, s, "/api/articles/{id}", registry.User, "read", "thread.read", false)
	reads(r, s, "/api/review/cases/{id}/article", registry.User, "moderator", "case.review", true)
	reads(r, s, "/api/admin/review/cases/{id}/article", registry.Admin, "reviewer", "case.review", true)
}

func source(c *registry.Call, q api.Check, review bool) (usecase.Source, error) {
	id, err := c.PathID("id")
	if err != nil {
		return usecase.Source{}, err
	}
	revision, err := domain.Revision(q)
	return usecase.Source{ID: id, Review: review, Revision: revision}, problem(err)
}

func reads(r *registry.Registry, s usecase.Service, path string, audience registry.Audience, prefix, permission string, review bool) {
	label := "读取当前可见的"
	if review {
		label = "通过指定案件查看审核范围内的"
	}
	registry.Handle(r, registry.Operation{
		ID: "publishing." + prefix + "Article", Owner: "publishing", Summary: label + "文章",
		Method: "GET", Path: path, Audience: audience, Permission: permission, Status: 200, Retry: "safe", Errors: []int{404, 409},
	}, func(c *registry.Call, q api.Check) (api.Article, error) {
		src, err := source(c, q, review)
		if err != nil {
			return api.Article{}, err
		}
		out, err := s.Read(c, c.Session.Account.Actor, src)
		return out, problem(err)
	})
	registry.Handle(r, registry.Operation{
		ID: "publishing." + prefix + "Attachment", Owner: "publishing", Summary: label + "文章原件",
		Method: "GET", Path: path + "/files/{file}", Audience: audience, Permission: permission, Status: 200, Retry: "safe", Errors: []int{404, 409},
	}, func(c *registry.Call, q api.Check) (registry.Attachment, error) {
		src, err := source(c, q, review)
		if err != nil {
			return registry.Attachment{}, err
		}
		id, err := c.PathID("file")
		if err != nil {
			return registry.Attachment{}, err
		}
		f, err := s.Open(c, c.Session.Account.Actor, src, id)
		return registry.Attachment{File: f.File, Name: f.Name, Size: f.Size}, problem(err)
	})
}
