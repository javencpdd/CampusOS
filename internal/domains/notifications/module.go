// Package notifications owns the local inbox and subscription preferences.
package notifications

import (
	"context"
	_ "embed"

	"github.com/google/uuid"

	community "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	moderation "github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/domains/notifications/api"
	routes "github.com/campusos/CampusOS/internal/domains/notifications/internal/http"
	"github.com/campusos/CampusOS/internal/domains/notifications/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/notifications/internal/usecase"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

//go:embed module.yaml
var descriptor string

type Sessions interface {
	CheckSession(context.Context, identity.Actor) error
}
type Forum interface {
	NoticeFacts(context.Context, []community.NoticeKey) (map[community.NoticeKey]community.Notice, error)
}
type Cases interface {
	NoticeRecipients(context.Context, uuid.UUID, int64) (moderation.Recipients, error)
	Outcomes(context.Context, uuid.UUID, []uuid.UUID) (map[uuid.UUID]moderation.Outcome, error)
}
type Module struct{ inbox usecase.Inbox }

func New(d *db.Database, users Sessions, forum Forum, cases Cases, aid api.AidUpdates) *Module {
	return &Module{inbox: usecase.Inbox{DB: d, Store: postgres.New(d), Sessions: users, Forum: forum, Cases: cases, Aid: aid}}
}
func (m *Module) Descriptor() string            { return descriptor }
func (m *Module) Register(r *registry.Registry) { routes.Register(r, m.inbox) }
func (m *Module) Worker() events.Worker {
	return events.Worker{Database: m.inbox.DB, Consumer: "notifications", Handle: m.inbox.Consume}
}
