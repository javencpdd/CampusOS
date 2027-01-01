package http

import (
	"errors"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func communityError(err error) error {
	switch {
	case errors.Is(err, api.ErrInvalid):
		return registry.BadInput
	case errors.Is(err, api.ErrConflict):
		return registry.Conflict
	case errors.Is(err, api.ErrNotFound):
		return registry.NotFound
	}
	return err
}
func publish(service Threads) registry.Handler[api.NewThread, api.Reference] {
	return func(c *registry.Call, in api.NewThread) (api.Reference, error) {
		ref, err := service.CreateThread(c, c.Session.Account.Actor, in)
		return ref, communityError(err)
	}
}
