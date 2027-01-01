package http

import (
	"errors"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func get(service Threads) registry.Handler[registry.Empty, api.Thread] {
	return func(c *registry.Call, _ registry.Empty) (api.Thread, error) {
		id, err := c.PathID("id")
		if err != nil {
			return api.Thread{}, registry.NotFound
		}
		thread, err := service.Get(c, c.Session.Account.Actor, id)
		if errors.Is(err, api.ErrNotFound) {
			return api.Thread{}, registry.NotFound
		}
		return thread, err
	}
}
