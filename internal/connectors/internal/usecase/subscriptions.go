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
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type DeliveryStore interface {
	Subscriptions(context.Context) ([]api.Subscription, error)
	Subscribe(context.Context, api.Subscribe, bool) (api.Reference, error)
	Unsubscribe(context.Context, uuid.UUID, int64) (api.Reference, error)
	Stage(context.Context, contract.Envelope, knowledge.Reference) error
	Next(context.Context) (domain.Job, error)
	Approved(context.Context, domain.Job) (bool, error)
	Held(context.Context, domain.Job) (bool, error)
	Skip(context.Context, domain.Job) error
	Begin(context.Context, domain.Job) error
	Finish(context.Context, domain.Job, domain.Outcome) error
	Deliveries(context.Context, bool, paging.Position) ([]api.Delivery, error)
	Review(context.Context, uuid.UUID, api.Review) (api.Reference, error)
}

type Sender interface {
	Endpoints() []api.Endpoint
	Deliver(context.Context, api.Endpoint, api.Publication) (int, error)
}

func (s Service) Webhooks(ctx context.Context, a identity.Actor) (api.Webhooks, error) {
	var out api.Webhooks
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		collections, err := s.Library.PublicCollections(ctx)
		if err != nil {
			return err
		}
		rows, err := s.Store.Subscriptions(ctx)
		if err != nil {
			return err
		}
		out = api.Webhooks{Endpoints: s.Sender.Endpoints(), Collections: collections, Subscriptions: []api.ManagedSubscription{}}
		for _, v := range rows {
			out.Subscriptions = append(out.Subscriptions, api.ManagedSubscription{Subscription: v, Current: domain.Active(v, out)})
		}
		return nil
	})
	if err != nil {
		return api.Webhooks{}, err
	}
	return out, nil
}

func (s Service) Subscribe(ctx context.Context, a identity.Actor, in api.Subscribe) (api.Reference, error) {
	if !domain.Valid(in.Change) || in.EndpointID == uuid.Nil || in.EndpointDigest == "" {
		return api.Reference{}, api.ErrInvalid
	}
	return s.command(ctx, a, in.CommandID, "subscribe", contract.ConnectorsSubscriptionChanged, in, func(ctx context.Context) (api.Reference, error) {
		target, ok := domain.Endpoint(in.SubscriptionScope, s.Sender.Endpoints())
		if !ok {
			return api.Reference{}, api.ErrConflict
		}
		if err := s.Library.PublicScope(ctx, in.Collection); err != nil {
			return api.Reference{}, err
		}
		return s.Store.Subscribe(ctx, in, target.Idempotent)
	})
}

func (s Service) Unsubscribe(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Change) (api.Reference, error) {
	if id == uuid.Nil || !domain.Valid(in) || in.ExpectedRevision == 0 {
		return api.Reference{}, api.ErrInvalid
	}
	return s.command(ctx, a, in.CommandID, "unsubscribe", contract.ConnectorsSubscriptionChanged, struct {
		ID    uuid.UUID
		Input api.Change
	}{id, in}, func(ctx context.Context) (api.Reference, error) {
		return s.Store.Unsubscribe(ctx, id, in.ExpectedRevision)
	})
}

func (s Service) Consume(ctx context.Context, e contract.Envelope) error {
	if !s.DB.InTransaction(ctx) || e.Name != contract.KnowledgeMaterialChanged || e.SchemaVersion != 1 {
		return events.ErrUnsupported
	}
	scope, err := s.Library.Publication(ctx, knowledge.Reference{ID: e.ResourceID, Revision: e.ResourceVersion})
	if errors.Is(err, knowledge.ErrHidden) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.Store.Stage(ctx, e, scope)
}
