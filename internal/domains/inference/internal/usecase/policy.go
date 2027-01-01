package usecase

import (
	"context"
	"errors"
	"regexp"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type Repository interface {
	Suspend(context.Context, uuid.UUID) error
	Ledger
	Policy(context.Context, bool) (api.Policy, error)
	Configure(context.Context, uuid.UUID, uuid.UUID, api.Configure) (api.Reference, error)
	Usage(context.Context, uuid.UUID) (domain.Usage, error)
	Records(context.Context, bool, paging.Position) ([]api.Record, error)
	Review(context.Context, uuid.UUID, uuid.UUID, api.Review) (api.Reference, error)
}

type Provider interface {
	Encode(api.Target, string, int) ([]byte, error)
	Send(context.Context, uuid.UUID, api.Target, []byte) (string, error)
	Targets() []api.Target
	Invalid() bool
}

type Service struct {
	DB       *db.Database
	Accounts api.Accounts
	Store    Repository
	Provider Provider
}

func (s Service) command(ctx context.Context, a identity.Actor, key uuid.UUID, op string, name contract.Name, input any, apply func(context.Context) (api.Reference, error)) (api.Reference, error) {
	if !a.Is(identity.Admin) {
		return api.Reference{}, identity.ErrForbidden
	}
	k := commands.Key{Actor: audit.Actor{ID: a.ID, Kind: string(a.Kind)}, Operation: "inference.admin." + op, ID: key}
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

func (s Service) Configure(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Configure) (api.Reference, error) {
	if !domain.Valid(in.Change) {
		return api.Reference{}, api.ErrInvalid
	}
	return s.command(ctx, a, in.CommandID, "configure", contract.InferencePolicyChanged, struct {
		ID   uuid.UUID
		Data api.Configure
	}{id, in}, func(ctx context.Context) (api.Reference, error) {
		if err := domain.Check(in, s.Provider.Targets()); err != nil {
			return api.Reference{}, err
		}
		return s.Store.Configure(ctx, id, a.ID, in)
	})
}

func (s Service) Management(ctx context.Context, a identity.Actor) (api.Management, error) {
	var out api.Management
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		p, err := s.Store.Policy(ctx, false)
		if err != nil {
			return err
		}
		u, err := s.Store.Usage(ctx, a.ID)
		if err != nil {
			return err
		}
		targets := s.Provider.Targets()
		_, ok := domain.Approved(p.Settings, targets)
		remaining := 0
		if ok {
			remaining = domain.Remaining(p, u)
		}
		out = api.Management{InvalidCatalog: s.Provider.Invalid(), PersonalUsed: u.Personal, Remaining: remaining, Policy: p, Targets: targets, Available: ok, Day: u.Day, Used: u.Total, Running: u.Active, Unresolved: u.Unresolved}
		return nil
	})
	if err != nil {
		return api.Management{}, err
	}
	return out, nil
}

func (s Service) Records(ctx context.Context, a identity.Actor, in api.Records) (api.Page, error) {
	if in.View != "" && in.View != "open" {
		return api.Page{}, api.ErrInvalid
	}
	scope := "inference/" + a.ID.String() + "/" + in.View
	p, err := paging.Parse(scope, in.Cursor)
	if err != nil {
		return api.Page{}, api.ErrInvalid
	}
	out := api.Page{Items: []api.Record{}}
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		rows, err := s.Store.Records(ctx, in.View == "open", p)
		if err != nil {
			return err
		}
		if len(rows) > paging.Size {
			rows = rows[:paging.Size]
			tail := rows[len(rows)-1]
			out.NextCursor = paging.Format(scope, tail.CreatedAt, tail.ID)
		}
		out.Items = append(out.Items, rows...)
		return nil
	})
	if err != nil {
		return api.Page{}, err
	}
	return out, nil
}

var evidence = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._/-]{2,79}$`)

func (s Service) Review(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Review) (api.Reference, error) {
	if id == uuid.Nil || !domain.Valid(in.Change) || !evidence.MatchString(in.EvidenceID) || (in.Reason != "provider-statement" && in.Reason != "gateway-receipt") || (in.Resolution != "unbilled" && in.Resolution != "billed") {
		return api.Reference{}, api.ErrInvalid
	}
	return s.command(ctx, a, in.CommandID, "review", contract.InferenceRunReviewed, struct {
		ID    uuid.UUID
		Input api.Review
	}{id, in}, func(ctx context.Context) (api.Reference, error) {
		return s.Store.Review(ctx, id, a.ID, in)
	})
}
