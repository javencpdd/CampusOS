package api

import (
	"context"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	review "github.com/campusos/CampusOS/internal/domains/moderation/api"
)

type Accounts interface {
	CheckSession(context.Context, identity.Actor) error
}
type Community interface {
	CheckBoard(context.Context, uuid.UUID) error
	LockOwned(context.Context, identity.Actor, uuid.UUID, string) error
	Get(context.Context, identity.Actor, uuid.UUID) (forum.Thread, error)
	Project(context.Context, identity.Actor, forum.Projection) (forum.Reference, error)
	Edit(context.Context, identity.Actor, forum.Edit) (forum.Reference, error)
}
type Library interface {
	Bind(context.Context, identity.Actor, assets.Binding, int64) (assets.Metadata, error)
	Unbind(context.Context, assets.Binding) error
	OpenBound(context.Context, assets.Binding) (assets.Opened, error)
}
type Cases interface {
	InReview(context.Context, uuid.UUID) (bool, error)
}
type Reviews interface {
	Detail(context.Context, identity.Actor, uuid.UUID) (review.Detail, error)
}
