package domain

import (
	"time"

	"github.com/google/uuid"

	community "github.com/campusos/CampusOS/internal/domains/community/api"
	moderation "github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/domains/notifications/api"
)

type Notice struct {
	ID         uuid.UUID
	Kind       string
	ResourceID uuid.UUID
	Revision   int64
	OccurredAt time.Time
	Read       bool
}

func (n Notice) Key() community.NoticeKey {
	return community.NoticeKey{Kind: n.Kind, ResourceID: n.ResourceID, Revision: n.Revision}
}

func (n Notice) Social() bool { return n.Kind == "like" || n.Kind == "reply" || n.Kind == "aid" }

// Render only the exact version for the current recipient. A missing source,
// a later case transition, or a revoked link makes the old entry invisible.
func (n Notice) Render(viewer uuid.UUID, facts map[community.NoticeKey]community.Notice, outcomes map[uuid.UUID]moderation.Outcome) (api.Item, bool) {
	item := api.Item{ID: n.ID, Kind: n.Kind, Read: n.Read, OccurredAt: n.OccurredAt}
	switch n.Kind {
	case "reply", "like", "aid":
		fact, ok := facts[n.Key()]
		if !ok || fact.RecipientID != viewer || fact.ThreadID == uuid.Nil {
			return api.Item{}, false
		}
		item.Title = fact.Title
		item.ThreadID = fact.ThreadID.String()
		if fact.ReplyID != uuid.Nil {
			item.ReplyID = fact.ReplyID.String()
		}
	case "decision", "report":
		o, ok := outcomes[n.ResourceID]
		if !ok || o.Revision != n.Revision || o.Author != (n.Kind == "decision") {
			return api.Item{}, false
		}
		item.State = string(o.State)
	default:
		return api.Item{}, false
	}
	return item, true
}
