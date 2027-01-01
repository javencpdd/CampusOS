package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/documents/api"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type Repository interface {
	PersonalPage(context.Context, identity.Actor, uuid.UUID, paging.Position, int) ([]api.Summary, error)
	Create(context.Context, uuid.UUID, domain.Head) error
	Lock(context.Context, uuid.UUID, uuid.UUID, bool) (domain.Head, error)
	Update(context.Context, domain.Head) error
	Delete(context.Context, uuid.UUID) error
	Insert(context.Context, uuid.UUID, domain.Version) error
	File(context.Context, uuid.UUID, int64) (domain.Version, error)
	Remove(context.Context, uuid.UUID, int64) error
	Versions(context.Context, uuid.UUID, int64) ([]domain.Version, error)
	Page(context.Context, uuid.UUID, bool, paging.Position) ([]api.Summary, error)
}
type Service struct {
	DB      *db.Database
	Store   Repository
	Users   api.Accounts
	Library api.Library
}
