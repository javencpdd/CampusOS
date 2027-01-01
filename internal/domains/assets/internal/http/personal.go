package http

import (
	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
	"strconv"
)

func personal(r *registry.Registry, s usecase.Service) {
	const files = "/me/files"
	const uploads = "/me/uploads"
	registry.Handle(r, registry.PersonalOperation("assets", "personalFiles", "列出本人授权的可用原件", "GET", files, identity.FilesList, 200, 0, "safe"),
		func(c *registry.Call, q api.PersonalQuery) (api.FilePage, error) {
			out, err := s.PersonalFiles(c, c.Personal, q)
			return out, problem(err)
		})
	registry.Handle(r, registry.PersonalOperation("assets", "personalFile", "查看本人授权的原件信息", "GET", files+"/{id}", identity.FilesList, 200, 0, "safe"),
		func(c *registry.Call, _ registry.Empty) (api.PersonalFile, error) {
			id, err := c.PathID("id")
			if err != nil {
				return api.PersonalFile{}, registry.NotFound
			}
			out, err := s.PersonalFile(c, c.Personal, id)
			return out, problem(err)
		})
	registry.Handle(r, registry.PersonalOperation("assets", "personalDownload", "下载指定修订的本人原件", "GET", files+"/{id}/content", identity.FilesDownload, 200, 0, "safe"),
		func(c *registry.Call, q api.ContentQuery) (registry.Attachment, error) {
			id, err := c.PathID("id")
			if err != nil {
				return registry.Attachment{}, registry.NotFound
			}
			rev, err := strconv.ParseInt(q.Revision, 10, 64)
			if err != nil || rev < 1 || rev > 1<<53-1 || strconv.FormatInt(rev, 10) != q.Revision {
				return registry.Attachment{}, registry.BadInput
			}
			v, err := s.PersonalOpen(c, c.Personal, id, rev)
			return registry.Attachment{File: v.File, Size: v.Size, Name: v.Name}, problem(err)
		})
	reserve := registry.PersonalOperation("assets", "personalReserve", "按用途和摘要预留本人上传容量", "POST", uploads, identity.FilesWrite, 201, 4096, "key")
	registry.Handle(r, reserve, func(c *registry.Call, in api.PersonalReserve) (api.Version, error) {
		if in.Size > api.MaxSize {
			return api.Version{}, registry.TooLarge
		}
		out, err := s.PersonalReserve(c, c.Personal, in)
		return out, problem(err)
	})
	registry.Handle(r, registry.PersonalOperation("assets", "personalUpload", "按预留长度和摘要写入不可变原件", "PUT", uploads+"/{id}/content", identity.FilesWrite, 200, api.MaxSize, "idempotent"),
		func(c *registry.Call, in registry.Upload) (api.Version, error) {
			id, err := c.PathID("id")
			if err != nil {
				return api.Version{}, registry.NotFound
			}
			out, err := s.PersonalUpload(c, c.Personal, id, in.Size, in.Reader)
			return out, problem(err)
		})
	registry.Handle(r, registry.PersonalOperation("assets", "personalCancel", "取消当前授权下未开始上传的预留", "DELETE", uploads+"/{id}", identity.FilesWrite, 204, 0, "idempotent"),
		func(c *registry.Call, _ registry.Empty) (registry.Empty, error) {
			id, err := c.PathID("id")
			if err != nil {
				return registry.Empty{}, registry.NotFound
			}
			return registry.Empty{}, problem(s.PersonalCancel(c, c.Personal, id))
		})
}
