package http

import (
	"errors"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/academics/api"
	"github.com/campusos/CampusOS/internal/domains/academics/internal/usecase"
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
	case errors.Is(err, api.ErrClosed):
		return registry.Problem{Status: 409, Code: "term_closed"}
	case errors.Is(err, api.ErrRange):
		return registry.Problem{Status: 409, Code: "term_would_exclude_entries"}
	case errors.Is(err, api.ErrOverlap):
		return registry.Problem{Status: 409, Code: "schedule_overlap"}
	}
	return err
}

const school = "/api/admin/terms"
const timetable = "/api/timetable/{term}"

func Register(r *registry.Registry, s usecase.Service) {
	list := func(c *registry.Call, _ registry.Empty) (api.Catalog, error) {
		return s.Catalog(c, c.Session.Account.Actor)
	}
	registry.Handle(r, registry.Operation{ID: "academics.terms", Owner: "academics", Summary: "读取校园学期与校历调整", Method: "GET", Path: "/api/terms", Audience: registry.User, Permission: "academics.read", Status: 200, Retry: "safe"}, list)
	registry.Handle(r, registry.Operation{ID: "academics.manageTerms", Owner: "academics", Summary: "查看校历和学期目录", Method: "GET", Path: school, Audience: registry.Admin, Permission: "academics.manage", Status: 200, Retry: "safe"}, list)
	registry.Handle(r, registry.Operation{ID: "academics.createTerm", Owner: "academics", Summary: "新建学期与校历", Method: "POST", Path: school, Audience: registry.Admin, Permission: "academics.manage", Status: 201, Retry: "key", MaxBytes: 192 << 10, Errors: []int{409}},
		func(c *registry.Call, in api.Manage) (api.Reference, error) {
			out, err := s.Manage(c, c.Session.Account.Actor, uuid.Nil, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "academics.updateTerm", Owner: "academics", Summary: "更新校历或调整学期开放状态", Method: "PUT", Path: school + "/{term}", Audience: registry.Admin, Permission: "academics.manage", Status: 200, Retry: "key", MaxBytes: 192 << 10, Errors: []int{404, 409}},
		func(c *registry.Call, in api.Manage) (api.Reference, error) {
			id, err := c.PathID("term")
			if err != nil {
				return api.Reference{}, err
			}
			out, err := s.Manage(c, c.Session.Account.Actor, id, in)
			return out, problem(err)
		})
	registry.Handle(r, registry.Operation{ID: "academics.timetable", Owner: "academics", Summary: "读取本人学期课表和逐日安排", Method: "GET", Path: timetable, Audience: registry.User, Permission: "academics.self", Status: 200, Retry: "safe", Errors: []int{404}},
		func(c *registry.Call, q api.WeekQuery) (api.Timetable, error) {
			id, err := c.PathID("term")
			if err != nil {
				return api.Timetable{}, err
			}
			out, err := s.Read(c, c.Session.Account.Actor, id, q)
			return out, problem(err)
		})
	registerEntry(r, s, "addEntry", "添加课程或个人安排", "POST", "", false)
	registerEntry(r, s, "updateEntry", "修改课程或个人安排", "PUT", "/{entry}", true)
	registry.Handle(r, registry.Operation{ID: "academics.removeEntry", Owner: "academics", Summary: "移除本人课表中的课程或个人安排", Method: "POST", Path: timetable + "/entries/{entry}/remove", Audience: registry.User, Permission: "academics.self", Status: 200, Retry: "key", MaxBytes: 1024, Errors: []int{404, 409}},
		func(c *registry.Call, in api.Change) (api.Reference, error) {
			term, err := c.PathID("term")
			if err != nil {
				return api.Reference{}, err
			}
			entry, err := c.PathID("entry")
			if err != nil {
				return api.Reference{}, err
			}
			out, err := s.Remove(c, c.Session.Account.Actor, term, entry, in)
			return out, problem(err)
		})
}
func registerEntry(r *registry.Registry, s usecase.Service, id, title, method, suffix string, edit bool) {
	registry.Handle(r, registry.Operation{ID: "academics." + id, Owner: "academics", Summary: title, Method: method, Path: timetable + "/entries" + suffix, Audience: registry.User, Permission: "academics.self", Status: 200, Retry: "key", MaxBytes: 4096, Errors: []int{404, 409}},
		func(c *registry.Call, in api.Save) (api.Reference, error) {
			term, err := c.PathID("term")
			if err != nil {
				return api.Reference{}, err
			}
			var entry uuid.UUID
			if edit {
				entry, err = c.PathID("entry")
				if err != nil {
					return api.Reference{}, err
				}
			}
			out, err := s.Save(c, c.Session.Account.Actor, term, entry, in)
			return out, problem(err)
		})
}
