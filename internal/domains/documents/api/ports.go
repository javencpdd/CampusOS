package api

import (
	"context"
	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

type Accounts interface {
	identity.PersonalDownloads
	CheckSession(context.Context, identity.Actor) error
}
type Library interface {
	BindPersonal(context.Context, identity.Actor, assets.Binding, int64, uuid.UUID, bool) (assets.Metadata, error)
	Bind(context.Context, identity.Actor, assets.Binding, int64) (assets.Metadata, error)
	OpenBound(context.Context, assets.Binding) (assets.Opened, error)
	Unbind(context.Context, assets.Binding) error
}
