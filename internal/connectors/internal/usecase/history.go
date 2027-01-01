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

func (s Service) Deliveries(ctx context.Context, a identity.Actor, in api.DeliveryQuery) (api.Deliveries, error) {
	if in.View != "" && in.View != "open" {
		return api.Deliveries{}, api.ErrInvalid
	}
	scope := "connectors/deliveries/" + a.ID.String() + "/" + in.View
	p, err := paging.Parse(scope, in.Cursor)
	if err != nil {
		return api.Deliveries{}, api.ErrInvalid
	}
	out := api.Deliveries{Items: []api.Delivery{}}
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		rows, err := s.Store.Deliveries(ctx, in.View == "open", p)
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
		return api.Deliveries{}, err
	}
	return out, nil
}

func (s Service) Review(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Review) (api.Reference, error) {
	if id == uuid.Nil || !domain.Valid(in.Change) || in.ExpectedRevision == 0 || (in.Resolution != "processed" && in.Resolution != "absent") {
		return api.Reference{}, api.ErrInvalid
	}
	return s.command(ctx, a, in.CommandID, "reviewDelivery", contract.ConnectorsDeliveryReviewed, struct {
		ID    uuid.UUID
		Input api.Review
	}{id, in}, func(ctx context.Context) (api.Reference, error) {
		return s.Store.Review(ctx, id, in)
	})
}
