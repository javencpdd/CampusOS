package assets

import (
	"context"
	"github.com/campusos/CampusOS/internal/domains/assets/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/google/uuid"
)

func (m *Module) UseDocumentCheck(check api.DocumentCheck) { m.service.Document = check }
func (m *Module) BindPersonal(ctx context.Context, a identity.Actor, b api.Binding, revision int64, document uuid.UUID, creating bool) (api.Metadata, error) {
	return m.service.BindPersonal(ctx, a, b, revision, document, creating)
}
