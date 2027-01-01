package identity

import (
	"context"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"

	"github.com/google/uuid"
)

func (m *Module) DisplayNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	return m.store.DisplayNames(ctx, ids)
}

// A display change participates in the profile revision. It does not modify
// the login, the credential revision, or the account's authorization epoch.
func (m *Module) ChangePersonalName(ctx context.Context, a api.Actor, raw string) error {
	if !m.database.InTransaction(ctx) {
		return api.ErrInvalid
	}
	if err := m.CheckPersonal(ctx, a, api.ProfileWrite); err != nil {
		return err
	}
	name, err := domain.DisplayName(raw)
	if err != nil {
		return err
	}
	return m.store.UpdateName(ctx, a.ID, name)
}
