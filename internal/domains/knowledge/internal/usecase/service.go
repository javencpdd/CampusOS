package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type Repository interface {
	Projection

	DocumentSelections
	Candidates(context.Context, []int64, []uuid.UUID, []uuid.UUID, paging.Position) ([]domain.Candidate, error)
	Collections(context.Context) ([]api.Managed, error)
	Directory(context.Context, uuid.UUID) ([]api.Collection, error)
	Collection(context.Context, uuid.UUID, uuid.UUID, bool) (api.Collection, error)
	SaveCollection(context.Context, uuid.UUID, api.SetCollection) (api.Reference, error)
	Save(context.Context, uuid.UUID, uuid.UUID, api.Write) (api.Reference, error)
	List(context.Context, uuid.UUID, bool, paging.Position) ([]api.Record, error)
	History(context.Context, uuid.UUID, int64) ([]api.Record, error)
	Revision(context.Context, api.Reference) (api.Revision, error)
	Edition(context.Context, uuid.UUID, api.Reference) (api.Edition, error)
}

type Service struct {
	DB        *db.Database
	Accounts  api.Accounts
	Forum     api.Forum
	Documents api.Documents
	Filters   Filters
	Store     Repository
}

func (s Service) reader(ctx context.Context, a identity.Actor) error {
	if a == (identity.Actor{}) {
		return nil
	}
	if !a.Is(identity.User) {
		return identity.ErrForbidden
	}
	return s.Accounts.CheckSession(ctx, a)
}

func (s Service) command(ctx context.Context, a identity.Actor, cmd uuid.UUID, op string, payload any, name contract.Name, apply func(context.Context) (api.Reference, error)) (api.Reference, error) {
	if !a.Is(identity.Admin) {
		return api.Reference{}, identity.ErrForbidden
	}
	k := commands.Key{Actor: audit.Actor{ID: a.ID, Kind: string(a.Kind)}, Operation: "knowledge." + op, ID: cmd}
	r, err := commands.Execute(ctx, s.DB, k, payload, name, func(ctx context.Context) error { return s.Accounts.RequireOwner(ctx, a) }, func(ctx context.Context) (commands.Result, error) {
		v, err := apply(ctx)
		return commands.Result(v), err
	})
	if errors.Is(err, commands.ErrConflict) {
		err = api.ErrConflict
	}
	if err != nil {
		return api.Reference{}, err
	}
	return api.Reference(r), nil
}

func (s Service) SetCollection(ctx context.Context, a identity.Actor, id uuid.UUID, input api.SetCollection) (api.Reference, error) {
	if !domain.Change(id, input.Change) {
		return api.Reference{}, api.ErrInvalid
	}
	in, err := domain.Collection(input)
	if err != nil {
		return api.Reference{}, err
	}
	op := "createCollection"
	if id != uuid.Nil {
		op = "updateCollection"
	}
	return s.command(ctx, a, in.CommandID, op, struct {
		ID    uuid.UUID
		Input api.SetCollection
	}{id, in}, contract.KnowledgeCollectionChanged, func(ctx context.Context) (api.Reference, error) {
		if len(in.Members) > 0 {
			names, err := s.Accounts.DisplayNames(ctx, in.Members)
			if err != nil {
				return api.Reference{}, err
			}
			if len(names) != len(in.Members) {
				return api.Reference{}, api.ErrMember
			}
		}
		return s.Store.SaveCollection(ctx, id, in)
	})
}

func (s Service) Write(ctx context.Context, a identity.Actor, id uuid.UUID, input api.Write) (api.Reference, error) {
	if !domain.Change(id, input.Change) {
		return api.Reference{}, api.ErrInvalid
	}
	in, err := domain.Material(input)
	if err != nil {
		return api.Reference{}, err
	}
	return s.save(ctx, a, id, in)
}

func (s Service) Withdraw(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Withdraw) (api.Reference, error) {
	if id == uuid.Nil || !domain.Change(id, in.Change) || !domain.Valid(in.Collection) {
		return api.Reference{}, api.ErrInvalid
	}
	return s.save(ctx, a, id, api.Write{Change: in.Change, Collection: in.Collection, Action: "withdraw"})
}

func (s Service) save(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Write) (api.Reference, error) {
	op := "createMaterial"
	if id != uuid.Nil {
		op = "reviseMaterial"
	}
	if in.Action == "withdraw" {
		op = "withdrawMaterial"
	}
	return s.command(ctx, a, in.CommandID, op, struct {
		ID    uuid.UUID
		Input api.Write
	}{id, in}, contract.KnowledgeMaterialChanged, func(ctx context.Context) (api.Reference, error) {
		c, err := s.Store.Collection(ctx, a.ID, in.Collection.ID, true)
		if err != nil {
			return api.Reference{}, err
		}
		if c.Reference != in.Collection || (!c.Enabled && in.Action == "publish") {
			return api.Reference{}, api.ErrConflict
		}
		return s.Store.Save(ctx, a.ID, id, in)
	})
}
