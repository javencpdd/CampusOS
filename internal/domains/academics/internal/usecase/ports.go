package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/academics/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Repository interface {
	Terms(context.Context) ([]api.Term, error)
	Term(context.Context, uuid.UUID, bool) (api.Term, error)
	Fits(context.Context, uuid.UUID, string, int) (bool, error)
	SaveTerm(context.Context, uuid.UUID, api.Manage) (api.Reference, error)
	Timetable(context.Context, uuid.UUID, uuid.UUID, bool) (api.Reference, error)
	Entries(context.Context, uuid.UUID) ([]api.Entry, error)
	SaveEntry(context.Context, uuid.UUID, uuid.UUID, api.Detail) error
	RemoveEntry(context.Context, uuid.UUID, uuid.UUID) error
	Advance(context.Context, api.Reference) error
}
type Service struct {
	DB       *db.Database
	Accounts api.Accounts
	Store    Repository
	Now      func() time.Time
}

func key(a identity.Actor, id uuid.UUID, operation string) commands.Key {
	return commands.Key{Actor: audit.Actor{ID: a.ID, Kind: string(a.Kind)}, ID: id, Operation: "academics." + operation}
}
func result(r commands.Result, err error) (api.Reference, error) {
	if errors.Is(err, commands.ErrConflict) {
		err = api.ErrConflict
	}
	return api.Reference(r), err
}
func (s Service) user(ctx context.Context, a identity.Actor) error {
	if !a.Is(identity.User) {
		return identity.ErrForbidden
	}
	return s.Accounts.CheckSession(ctx, a)
}
func (s Service) today() string {
	return s.Now().In(time.FixedZone("UTC+08:00", 8*3600)).Format(time.DateOnly)
}
