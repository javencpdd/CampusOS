package http

import (
	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func boards(service Threads) registry.Handler[registry.Empty, api.BoardList] {
	return func(c *registry.Call, _ registry.Empty) (api.BoardList, error) {
		return service.Boards(c, c.Session.Account.Actor)
	}
}
func list(service Threads) registry.Handler[api.ThreadQuery, api.ThreadPage] {
	return func(c *registry.Call, q api.ThreadQuery) (api.ThreadPage, error) {
		page, err := service.List(c, c.Session.Account.Actor, q)
		return page, communityError(err)
	}
}
