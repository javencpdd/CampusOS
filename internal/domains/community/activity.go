package community

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

func activityKind(kind string) bool { return kind == api.MutualAid || kind == api.Secondhand }

func (m *Module) Activity(ctx context.Context, a identity.Actor, id uuid.UUID, kind string, write bool) (api.Activity, error) {
	if !m.database.InTransaction(ctx) || !activityKind(kind) || id == uuid.Nil {
		return api.Activity{}, api.ErrInvalid
	}
	if err := usecase.RequireUser(ctx, m.sessions, a); err != nil {
		return api.Activity{}, err
	}
	return m.store.Activity(ctx, a.ID, id, kind, write)
}

func (m *Module) SetActivity(ctx context.Context, post api.Reference, kind string, in api.FeedUpdate) error {
	if !m.database.InTransaction(ctx) || !activityKind(kind) || in.Revision < 1 || strings.TrimSpace(in.Label) == "" || utf8.RuneCountInString(in.Label) > 24 {
		return api.ErrInvalid
	}
	return m.store.SetActivity(ctx, post, kind, in)
}
