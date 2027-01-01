package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type Repository interface {
	DeliveryStore
	MailStore
	MailRecords(context.Context, bool, paging.Position) ([]api.MailRecord, error)
	ReviewMail(context.Context, uuid.UUID, api.Review) (api.Reference, error)
	Bindings(context.Context) ([]api.Binding, error)
	Binding(context.Context, identity.Machine, string) (api.Binding, error)
	SetBinding(context.Context, api.SetBinding) (api.Reference, error)
	Disable(context.Context, uuid.UUID, int64) (api.Reference, error)
	Replay(context.Context, domain.Receipt) ([]knowledge.Citation, bool, error)
	SaveReceipt(context.Context, domain.Receipt) error
	Records(context.Context, paging.Position) ([]api.Record, error)
}

type Service struct {
	DB       *db.Database
	Accounts api.Accounts
	Machines api.Machines
	Library  api.Library
	Store    Repository
	Sender   Sender
	Relay    Relay
}

func (s Service) command(ctx context.Context, a identity.Actor, key uuid.UUID, op string, name contract.Name, input any, apply func(context.Context) (api.Reference, error)) (api.Reference, error) {
	if !a.Is(identity.Admin) {
		return api.Reference{}, identity.ErrForbidden
	}
	k := commands.Key{Actor: audit.Actor{ID: a.ID, Kind: string(a.Kind)}, Operation: "connectors." + op, ID: key}
	v, err := commands.Execute(ctx, s.DB, k, input, name, func(ctx context.Context) error { return s.Accounts.RequireOwner(ctx, a) }, func(ctx context.Context) (commands.Result, error) {
		ref, err := apply(ctx)
		return commands.Result(ref), err
	})
	if errors.Is(err, commands.ErrConflict) {
		err = api.ErrConflict
	}
	if err != nil {
		return api.Reference{}, err
	}
	return api.Reference(v), nil
}
