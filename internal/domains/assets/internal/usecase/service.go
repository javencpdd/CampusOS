package usecase

import (
	"context"
	"errors"
	"io"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/platform/observability/trace"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type Store interface {
	SaveIntent(context.Context, uuid.UUID, domain.Intent) error
	Intent(context.Context, uuid.UUID) (domain.Intent, error)
	ClaimUpload(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error
	PersonalFiles(context.Context, identity.Actor, uuid.UUID, paging.Position, int) ([]api.PersonalFile, error)
	Overview(context.Context) (api.Overview, error)
	Differences(context.Context) (api.Inspection, error)
	BindingCount(context.Context) (int64, error)
	Holds(context.Context, []uuid.UUID) (map[uuid.UUID]domain.Hold, error)
	Originals(context.Context, uuid.UUID) ([]domain.Object, error)
	States(context.Context, []uuid.UUID) (map[uuid.UUID]string, error)
	Save(context.Context, *api.Inspection) (uuid.UUID, error)
	Usage(context.Context, uuid.UUID, int64) (api.Usage, error)
	Reserve(context.Context, uuid.UUID, api.Reserve, string, int64) (api.Version, error)
	Owned(context.Context, uuid.UUID, uuid.UUID, bool) (domain.Object, error)
	List(context.Context, uuid.UUID, string, paging.Position) ([]api.Entry, error)
	Move(context.Context, domain.Object, string, string) (api.Version, error)
	Adjust(context.Context, uuid.UUID, int64, int64) error
	Add(context.Context, api.Binding) error
	Drop(context.Context, api.Binding) error
	Bound(context.Context, api.Binding) (domain.Object, error)
	Linked(context.Context, uuid.UUID) (bool, error)
	Due(context.Context) (domain.Object, error)
	Postpone(context.Context, uuid.UUID) error
}

type Files interface {
	Integrity(context.Context, domain.Object) (bool, bool, error)
	Walk(context.Context, func([]domain.Stored) error) error
	Check() error
	Stage(context.Context, domain.Object, io.Reader) (string, error)
	Match(context.Context, domain.Object, io.Reader) error
	Seal(uuid.UUID) error
	Read(context.Context, domain.Object) (api.Opened, error)
	Remove(uuid.UUID) error
}

type Service struct {
	DB       *db.Database
	Document api.DocumentCheck
	Sessions interface {
		identity.PersonalDownloads
		CheckSession(context.Context, identity.Actor) error
		RequireOwner(context.Context, identity.Actor) error
	}
	Store    Store
	Files    Files
	Capacity int64
}

func (s Service) current(ctx context.Context, a identity.Actor) error {
	if !a.Is(identity.User) {
		return identity.ErrForbidden
	}
	return s.Sessions.CheckSession(ctx, a)
}

func (s Service) record(ctx context.Context, a audit.Actor, event contract.Name, v api.Version) error {
	tx := s.DB.SQL(ctx)
	if err := audit.Record(ctx, tx, a, string(event), v.ID, v.Revision); err != nil {
		return err
	}
	return events.Append(ctx, tx, event, v.ID, v.Revision, trace.Correlation(ctx))
}

func (s Service) change(ctx context.Context, a identity.Actor, op string, command uuid.UUID, input any, event contract.Name, apply func(context.Context) (api.Version, error)) (api.Version, error) {
	if s.Files == nil || s.Files.Check() != nil {
		return api.Version{}, api.ErrUnavailable
	}
	if !a.Is(identity.User) {
		return api.Version{}, identity.ErrForbidden
	}
	key := commands.Key{Actor: audit.Actor{Kind: string(a.Kind), ID: a.ID}, Operation: op, ID: command}
	out, err := commands.Execute(ctx, s.DB, key, input, event, func(ctx context.Context) error {
		return s.current(ctx, a)
	}, func(ctx context.Context) (commands.Result, error) {
		v, err := apply(ctx)
		return commands.Result{ID: v.ID, Revision: v.Revision}, err
	})
	if errors.Is(err, commands.ErrConflict) {
		return api.Version{}, api.ErrConflict
	}
	return api.Version{ID: out.ID, Revision: out.Revision}, err
}
