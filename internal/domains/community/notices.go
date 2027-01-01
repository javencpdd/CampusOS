package community

import (
	"context"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

func (m *Module) NoticeFacts(ctx context.Context, keys []api.NoticeKey) (map[api.NoticeKey]api.Notice, error) {
	return m.store.NoticeFacts(ctx, keys)
}
