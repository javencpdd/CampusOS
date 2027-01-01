package community

import (
	"context"
	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/google/uuid"
)

// Reportable never returns text or facts about owner-only or withdrawn posts.
func (m *Module) Reportable(ctx context.Context, actor identity.Actor, kind string, id uuid.UUID) (api.Evidence, error) {
	if !m.database.InTransaction(ctx) {
		return api.Evidence{}, identity.ErrForbidden
	}
	if err := usecase.RequireUser(ctx, m.sessions, actor); err != nil {
		return api.Evidence{}, err
	}
	e, err := m.store.Subject(ctx, kind, id, true)
	if err != nil {
		return api.Evidence{}, err
	}
	if !e.Published {
		return api.Evidence{}, api.ErrNotFound
	}
	e.Title, e.Body = "", ""
	return e, nil
}

func (m *Module) ReviewSubject(ctx context.Context, actor identity.Actor, board uuid.UUID, kind string, id uuid.UUID, write bool) (api.Evidence, error) {
	if !m.database.InTransaction(ctx) {
		return api.Evidence{}, identity.ErrForbidden
	}
	if err := m.sessions.RequireReviewer(ctx, actor, board); err != nil {
		return api.Evidence{}, err
	}
	e, err := m.store.Subject(ctx, kind, id, write)
	if err != nil {
		return api.Evidence{}, err
	}
	if e.BoardID != board {
		return api.Evidence{}, api.ErrNotFound
	}
	return e, nil
}
func (m *Module) SetPublication(ctx context.Context, actor identity.Actor, e api.Evidence, publish bool) (api.Reference, error) {
	return usecase.SetPublication(ctx, m.database, m.sessions, m.store, actor, e, publish)
}

func (m *Module) ReviewBoards(ctx context.Context, scope identity.Scope) (api.BoardList, error) {
	boards, err := m.store.EnabledBoards(ctx)
	if err != nil {
		return api.BoardList{}, err
	}
	allowed := map[uuid.UUID]bool{}
	for _, id := range scope.Boards {
		allowed[id] = true
	}
	out := api.BoardList{Items: []api.Board{}}
	for _, b := range boards {
		if scope.Owner || allowed[b.ID] {
			out.Items = append(out.Items, b)
		}
	}
	return out, nil
}
