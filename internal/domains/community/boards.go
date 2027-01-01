package community

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/community/internal/usecase"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

func (m *Module) AddBoard(ctx context.Context, actor identity.Actor, in api.NewBoard) (api.Reference, error) {
	return usecase.AddBoard(ctx, m.database, m.sessions, m.store, actor, in)
}
func (m *Module) EditBoard(ctx context.Context, actor identity.Actor, id uuid.UUID, in api.EditBoard) (api.Reference, error) {
	return usecase.EditBoard(ctx, m.database, m.sessions, m.store, actor, id, in)
}
func (m *Module) ManagedBoards(ctx context.Context, actor identity.Actor) (api.Administration, error) {
	return usecase.ManagedBoards(ctx, m.database, m.sessions, m.store, actor)
}

// Directory serves only board facts. It needs no access to sessions or
// identity, so authorization checks cannot call back into themselves.
type Directory struct{ store *postgres.Store }

func NewDirectory(database *db.Database) *Directory { return &Directory{store: postgres.New(database)} }

// BoardEnabled holds a share lock until the enclosing transaction commits.
// It contains no account or role logic.
func (m *Directory) BoardEnabled(ctx context.Context, id uuid.UUID) (bool, error) {
	err := m.store.CheckBoard(ctx, id)
	if errors.Is(err, api.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}
