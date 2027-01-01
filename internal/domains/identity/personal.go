package identity

import (
	"context"
	"io"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

func (m *Module) ResolvePersonal(ctx context.Context, token, action, operation, method string) (api.Actor, error) {
	return m.personal.Resolve(ctx, token, action, operation, method)
}
func (m *Module) CheckPersonal(ctx context.Context, a api.Actor, actions ...string) error {
	return m.personal.Check(ctx, a, actions...)
}
func (m *Module) ExpirePersonal(ctx context.Context) { m.personal.Worker(ctx) }

func (m *Module) ProtectDownload(ctx context.Context, a api.Actor, size int64, file io.ReadCloser, check func(context.Context) error) (io.ReadCloser, error) {
	return m.personal.ProtectDownload(ctx, a, size, file, check)
}
