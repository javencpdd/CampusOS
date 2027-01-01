package usecase

import (
	"context"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/platform/observability/trace"
)

type Projector interface {
	InsertProjection(context.Context, uuid.UUID, string, api.NewThread) (api.Reference, error)
	EditProjection(context.Context, uuid.UUID, api.Edit) (api.Reference, error)
}

func Project(ctx context.Context, d *db.Database, sessions Sessions, store Projector, a identity.Actor, in api.Projection) (api.Reference, error) {
	if !d.InTransaction(ctx) {
		return api.Reference{}, api.ErrInvalid
	}
	if err := RequireUser(ctx, sessions, a); err != nil {
		return api.Reference{}, err
	}
	switch in.Kind {
	case api.Article:
	case api.MutualAid, api.Secondhand:
		if in.Visibility != api.Members {
			return api.Reference{}, api.ErrInvalid
		}
	default:
		return api.Reference{}, api.ErrInvalid
	}
	post, err := domain.Normalize(api.NewThread{BoardID: in.BoardID, Title: in.Title, Body: in.Body, Visibility: in.Visibility})
	if err != nil {
		return api.Reference{}, err
	}
	v, err := store.InsertProjection(ctx, a.ID, in.Kind, post)
	if err != nil {
		return api.Reference{}, err
	}
	return v, recordProjection(ctx, d, a, v, contract.CommunityThreadPublished)
}

func Edit(ctx context.Context, d *db.Database, sessions Sessions, store Projector, a identity.Actor, in api.Edit) (api.Reference, error) {
	if !d.InTransaction(ctx) || in.ID == uuid.Nil || in.Revision < 1 || in.Kind != api.Article {
		return api.Reference{}, api.ErrInvalid
	}
	if err := RequireUser(ctx, sessions, a); err != nil {
		return api.Reference{}, err
	}
	title, body, err := domain.Text(in.Title, in.Body)
	if err != nil {
		return api.Reference{}, err
	}
	in.Title, in.Body = title, body
	v, err := store.EditProjection(ctx, a.ID, in)
	if err != nil {
		return api.Reference{}, err
	}
	return v, recordProjection(ctx, d, a, v, contract.CommunityThreadUpdated)
}

func recordProjection(ctx context.Context, d *db.Database, a identity.Actor, v api.Reference, name contract.Name) error {
	q := d.SQL(ctx)
	if err := audit.Record(ctx, q, audit.Actor{Kind: "user", ID: a.ID}, string(name), v.ID, v.Revision); err != nil {
		return err
	}
	return events.Append(ctx, q, name, v.ID, v.Revision, trace.Correlation(ctx))
}
