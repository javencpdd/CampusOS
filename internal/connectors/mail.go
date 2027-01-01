package connectors

import (
	"context"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

func (m *Module) MailEnabled() bool                  { return m.service.MailEnabled() }
func (m *Module) MailReady(ctx context.Context) bool { return m.service.Relay.Ready(ctx) }
func (m *Module) EnqueueMail(ctx context.Context, msg identity.Mail) error {
	return m.service.EnqueueMail(ctx, msg)
}
func (m *Module) DispatchMail(ctx context.Context) error { return m.service.DispatchMail(ctx) }
func (m *Module) RunMail(ctx context.Context)            { m.service.RunMail(ctx) }
