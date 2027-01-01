package knowledge

import (
	"context"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

// These methods require a transaction owned by the connector. Never
// reuse a browser account to service a machine request.
func (m *Module) PublicCollections(ctx context.Context) ([]api.Collection, error) {
	return m.service.PublicCollections(ctx)
}
func (m *Module) PublicScope(ctx context.Context, ref api.Reference) error {
	return m.service.PublicScope(ctx, ref)
}
func (m *Module) FindPublic(ctx context.Context, scope api.Reference, text string) ([]api.Citation, error) {
	return m.service.FindPublic(ctx, scope, text)
}
func (m *Module) OpenPublic(ctx context.Context, scope api.Reference, refs []api.Citation) ([]api.Reading, error) {
	return m.service.OpenPublic(ctx, scope, refs)
}
func (m *Module) Publication(ctx context.Context, ref api.Reference) (api.Reference, error) {
	return m.service.Publication(ctx, ref)
}
