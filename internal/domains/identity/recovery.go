package identity

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

func (m *Module) MailActive(ctx context.Context, id uuid.UUID, purpose string) (bool, error) {
	if !m.database.InTransaction(ctx) {
		return false, api.ErrInvalid
	}
	if purpose == api.MailRegistration {
		return m.registration(nil).MailActive(ctx, id)
	}
	return m.store.MailActive(ctx, id)
}
func (m *Module) ExpireChallenges(ctx context.Context) {
	t := time.NewTimer(0)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		_ = m.store.ClearExpired(ctx)
		_ = m.store.ClearExpiredRegistration(ctx)
		t.Reset(10 * time.Minute)
	}
}
