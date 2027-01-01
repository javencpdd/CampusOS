package http

import (
	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/documents/api"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/domain"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func personal(r *registry.Registry, s usecase.Service) {
	const path = "/me/documents"
	read := func(name, label, suffix, action string) registry.Operation {
		return registry.PersonalOperation("documents", name, label, "GET", path+suffix, action, 200, 0, "safe")
	}
	write := func(name, label, method, suffix string, status int) registry.Operation {
		return registry.PersonalOperation("documents", name, label, method, path+suffix, identity.FilesWrite, status, 4096, "key")
	}
	registry.Handle(r, read("personalList", "查看本人的文档清单", "", identity.FilesList), func(c *registry.Call, in assets.PersonalQuery) (api.Page, error) {
		out, err := s.PersonalList(c, c.Personal, in)
		return out, problem(err)
	})
	registry.Handle(r, read("personalDetail", "查看本人文档及当前版本", "/{id}", identity.FilesList), func(c *registry.Call, _ registry.Empty) (api.Summary, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Summary{}, registry.NotFound
		}
		out, err := s.PersonalItem(c, c.Personal, id)
		return out, problem(err)
	})
	registry.Handle(r, read("personalContent", "下载指定修订文档的当前版本", "/{id}/content", identity.FilesDownload), func(c *registry.Call, q assets.ContentQuery) (registry.Attachment, error) {
		id, err := c.PathID("id")
		if err != nil {
			return registry.Attachment{}, registry.NotFound
		}
		rev, err := domain.Positive(q.Revision)
		if err != nil {
			return registry.Attachment{}, problem(err)
		}
		file, err := s.PersonalOpen(c, c.Personal, api.Reference{ID: id, Revision: rev})
		return registry.Attachment{Name: file.Name, Size: file.Size, File: file.File}, problem(err)
	})
	registry.Handle(r, write("personalCreate", "新建本人文档", "POST", "", 201), func(c *registry.Call, in api.Create) (api.Reference, error) {
		out, err := s.PersonalCreate(c, c.Personal, in)
		return out, problem(err)
	})
	registry.Handle(r, write("personalRename", "按修订重命名本人文档", "PATCH", "/{id}", 200), func(c *registry.Call, in api.Rename) (api.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Reference{}, registry.NotFound
		}
		out, err := s.PersonalRename(c, c.Personal, id, in)
		return out, problem(err)
	})
	registry.Handle(r, write("personalReplace", "追加并选用本人文档的新版本", "POST", "/{id}/versions", 200), func(c *registry.Call, in api.Replace) (api.Reference, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Reference{}, registry.NotFound
		}
		out, err := s.PersonalReplace(c, c.Personal, id, in)
		return out, problem(err)
	})
}
