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

func (s Service) MailQueue(ctx context.Context, a identity.Actor, in api.DeliveryQuery) (api.MailQueue, error) {
	if in.View != "" && in.View != "open" {
		return api.MailQueue{}, api.ErrInvalid
	}
	scope := "connectors/mail/" + a.ID.String() + "/" + in.View
	p, err := paging.Parse(scope, in.Cursor)
	if err != nil {
		return api.MailQueue{}, api.ErrInvalid
	}
	out := api.MailQueue{Available: s.MailEnabled(), Items: []api.MailRecord{}}
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		rows, err := s.Store.MailRecords(ctx, in.View == "open", p)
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
		return api.MailQueue{}, err
	}
	return out, nil
}
func (s Service) ReviewMail(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Review) (api.Reference, error) {
	if id == uuid.Nil || !domain.Valid(in.Change) || in.ExpectedRevision == 0 || (in.Resolution != "processed" && in.Resolution != "absent") {
		return api.Reference{}, api.ErrInvalid
	}
	return s.command(ctx, a, in.CommandID, "reviewMail", contract.ConnectorsMailReviewed, struct {
		ID    uuid.UUID
		Input api.Review
	}{id, in}, func(ctx context.Context) (api.Reference, error) {
		return s.Store.ReviewMail(ctx, id, in)
	})
}
