package http

import (
	"context"
	"errors"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/usecase"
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
	case errors.Is(err, api.ErrText):
		return registry.Problem{Status: 409, Code: "text_index_unavailable"}
	case errors.Is(err, api.ErrCapacity):
		return registry.Problem{Status: 409, Code: "document_index_full"}
	case errors.Is(err, api.ErrMember):
		return registry.Problem{Status: 409, Code: "unavailable_member"}
	case errors.Is(err, api.ErrFull):
		return registry.Problem{Status: 409, Code: "collections_full"}
	}
	return err
}

const admin = "/api/admin/knowledge"
const campus = "/api/knowledge"
const public = "/api/public/knowledge"
const listing = "/collections/{id}/materials"
const material = "/materials/{id}"

func get(id, label, path string, audience registry.Audience) registry.Operation {
	permission := "knowledge.read"
	if audience == registry.Admin {
		permission = "knowledge.manage"
	}
	if audience == registry.Guest {
		permission = "knowledge.public"
	}
	return registry.Operation{ID: "knowledge." + id, Owner: "knowledge", Summary: label, Method: "GET", Path: path,
		Audience: audience, Permission: permission, Status: 200, Retry: "safe", Errors: []int{404}}
}

func byID[I, O any](fn func(context.Context, identity.Actor, uuid.UUID, I) (O, error)) func(*registry.Call, I) (O, error) {
	return func(c *registry.Call, in I) (O, error) {
		id, err := c.PathID("id")
		if err != nil {
			var zero O
			return zero, err
		}
		out, err := fn(c, c.Session.Account.Actor, id, in)
		return out, problem(err)
	}
}

func write[I any](r *registry.Registry, id, label, path, method string, status int, fn func(context.Context, identity.Actor, uuid.UUID, I) (api.Reference, error)) {
	op := registry.Operation{ID: "knowledge." + id, Owner: "knowledge", Summary: label, Method: method, Path: admin + path,
		Audience: registry.Admin, Permission: "knowledge.manage", Status: status, Retry: "key", Errors: []int{404, 409}, MaxBytes: 160 << 10}
	if status == 201 {
		registry.Handle(r, op, func(c *registry.Call, in I) (api.Reference, error) {
			out, err := fn(c, c.Session.Account.Actor, uuid.Nil, in)
			return out, problem(err)
		})
		return
	}
	registry.Handle(r, op, byID(fn))
}

func Register(r *registry.Registry, s usecase.Service) {
	personal(r, s)
	indexRoutes(r, s)
	searchRoutes(r, s)
	documentRoutes(r, s)
	registry.Handle(r, get("manageCollections", "列出官方资料集合与成员", admin+"/collections", registry.Admin), func(c *registry.Call, _ registry.Empty) (api.Management, error) {
		return s.Management(c, c.Session.Account.Actor)
	})
	write(r, "createCollection", "新建官方资料集合", "/collections", "POST", 201, s.SetCollection)
	write(r, "updateCollection", "调整集合访问范围和成员", "/collections/{id}", "PUT", 200, s.SetCollection)
	registry.Handle(r, get("manageMaterials", "列出集合内最新资料与发布状态", admin+listing, registry.Admin),
		byID(func(ctx context.Context, a identity.Actor, id uuid.UUID, in api.PageQuery) (api.Records, error) {
			return s.Records(ctx, a, id, in, true)
		}))
	registry.Handle(r, get("history", "查看官方资料修订记录", admin+material+"/history", registry.Admin), byID(s.History))
	registry.Handle(r, get("revision", "核对官方资料的指定版本", admin+material, registry.Admin), byID(s.Revision))
	write(r, "createMaterial", "新建官方资料", "/materials", "POST", 201, s.Write)
	write(r, "reviseMaterial", "保存草稿或发布新版本", material, "PUT", 200, s.Write)
	write(r, "withdrawMaterial", "撤回已发布资料", material+"/withdraw", "POST", 200, s.Withdraw)
	for _, route := range []struct {
		prefix                string
		audience              registry.Audience
		directory, list, read string
	}{
		{campus, registry.User, "collections", "materials", "edition"},
		{public, registry.Guest, "publicCollections", "publicMaterials", "publicEdition"},
	} {
		registry.Handle(r, get(route.directory, "列出可读的官方资料集合", route.prefix+"/collections", route.audience),
			func(c *registry.Call, _ registry.Empty) (api.Directory, error) {
				return s.Directory(c, c.Session.Account.Actor)
			})
		registry.Handle(r, get(route.list, "浏览集合内已发布资料", route.prefix+listing, route.audience), byID(s.List))
		registry.Handle(r, get(route.read, "读取当前仍可访问的已发布版本", route.prefix+material, route.audience), byID(s.Edition))
	}
}
