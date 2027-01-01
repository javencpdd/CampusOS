package usecase

import (
	"context"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	community "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/platform/events"
)

func (i Inbox) Consume(ctx context.Context, e contract.Envelope) error {
	switch e.Name {
	case contract.CommunityReplyPublished, contract.CommunityLikeChanged, contract.MutualaidRequestChanged:
		key := community.NoticeKey{Kind: "reply", ResourceID: e.ResourceID, Revision: e.ResourceVersion}
		if e.Name == contract.CommunityLikeChanged {
			key.Kind = "like"
		}
		if e.Name == contract.MutualaidRequestChanged {
			key.Kind = "aid"
		}
		data, _, err := i.socialFacts(ctx, []community.NoticeKey{key})
		if err != nil {
			return err
		}
		if n, ok := data[key]; ok {
			return i.Store.Deliver(ctx, e, key.Kind, []uuid.UUID{n.RecipientID})
		}
		return nil
	case contract.ModerationCaseDecided:
		recipients, err := i.Cases.NoticeRecipients(ctx, e.ResourceID, e.ResourceVersion)
		if err != nil {
			return err
		}
		if recipients.Author != uuid.Nil {
			if err = i.Store.Deliver(ctx, e, "decision", []uuid.UUID{recipients.Author}); err != nil {
				return err
			}
		}
		return i.Store.Deliver(ctx, e, "report", recipients.Reporters)
	default:
		return events.ErrUnsupported
	}
}
