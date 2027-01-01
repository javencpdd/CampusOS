package usecase

import (
	"context"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s Service) Directory(ctx context.Context, a identity.Actor) (api.Directory, error) {
	var out api.Directory
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		collections, err := s.Library.PublicCollections(ctx)
		if err != nil {
			return err
		}
		rows, err := s.Store.Bindings(ctx)
		if err != nil {
			return err
		}
		out = api.Directory{Machines: s.Machines.Machines(), Collections: collections, Bindings: []api.Managed{}}
		for _, v := range rows {
			out.Bindings = append(out.Bindings, api.Managed{Binding: v, Current: domain.Current(v, out)})
		}
		return nil
	})
	if err != nil {
		return api.Directory{}, err
	}
	return out, nil
}

func (s Service) SetBinding(ctx context.Context, a identity.Actor, in api.SetBinding) (api.Reference, error) {
	if !domain.Valid(in.Change) || !domain.ValidAccess(in.Access) {
		return api.Reference{}, api.ErrInvalid
	}
	return s.command(ctx, a, in.CommandID, "setBinding", contract.ConnectorsBindingChanged, in, func(ctx context.Context) (api.Reference, error) {
		if !domain.Identified(in.Access, s.Machines.Machines()) {
			return api.Reference{}, api.ErrConflict
		}
		if err := s.Library.PublicScope(ctx, in.Collection); err != nil {
			return api.Reference{}, err
		}
		return s.Store.SetBinding(ctx, in)
	})
}

func (s Service) Disable(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Change) (api.Reference, error) {
	if id == uuid.Nil || !domain.Valid(in) || in.ExpectedRevision == 0 {
		return api.Reference{}, api.ErrInvalid
	}
	return s.command(ctx, a, in.CommandID, "disableBinding", contract.ConnectorsBindingChanged, struct {
		ID    uuid.UUID
		Input api.Change
	}{id, in}, func(ctx context.Context) (api.Reference, error) {
		return s.Store.Disable(ctx, id, in.ExpectedRevision)
	})
}

func (s Service) Records(ctx context.Context, a identity.Actor, in api.Records) (api.Page, error) {
	scope := "connectors/receipts/" + a.ID.String()
	p, err := paging.Parse(scope, in.Cursor)
	if err != nil {
		return api.Page{}, api.ErrInvalid
	}
	out := api.Page{Items: []api.Record{}}
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		rows, err := s.Store.Records(ctx, p)
		if err != nil {
			return err
		}
		if len(rows) > paging.Size {
			rows = rows[:paging.Size]
			tail := rows[len(rows)-1]
			out.NextCursor = paging.Format(scope, tail.RecordedAt, tail.ID)
		}
		out.Items = append(out.Items, rows...)
		return nil
	})
	if err != nil {
		return api.Page{}, err
	}
	return out, nil
}
