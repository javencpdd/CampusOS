package community

import (
	"context"
	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/google/uuid"
)

func (m *Module) personal() usecase.Personal {
	return usecase.Personal{DB: m.database, Users: m.sessions, Store: m.store}
}
func (m *Module) PersonalCampus(ctx context.Context, a identity.Actor, q api.PersonalFilter) (api.PostPage, error) {
	return m.personal().List(ctx, a, q, identity.CampusRead)
}
func (m *Module) PersonalSelection(ctx context.Context, a identity.Actor, q api.PersonalFilter) (api.PostSelection, error) {
	return m.personal().SearchSelection(ctx, a, q)
}
func (m *Module) PersonalBatch(ctx context.Context, a identity.Actor, sel api.PostSelection, ids []uuid.UUID) ([]api.LivePost, error) {
	return m.personal().SearchBatch(ctx, a, sel, ids)
}
