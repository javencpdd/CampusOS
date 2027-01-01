package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Owner interface {
	RequireOwner(context.Context, identity.Actor) error
}
type BoardStore interface {
	InsertBoard(context.Context, string) (api.Board, error)
	UpdateBoard(context.Context, uuid.UUID, api.EditBoard) (api.Reference, error)
	ManagedBoards(context.Context) (api.Administration, error)
}

func ManagedBoards(ctx context.Context, database *db.Database, auth Owner, store BoardStore, actor identity.Actor) (api.Administration, error) {
	var result api.Administration
	err := database.Within(ctx, func(ctx context.Context) error {
		if err := auth.RequireOwner(ctx, actor); err != nil {
			return err
		}
		var err error
		result, err = store.ManagedBoards(ctx)
		return err
	})
	return result, err
}

func AddBoard(ctx context.Context, database *db.Database, auth Owner, store BoardStore, actor identity.Actor, in api.NewBoard) (api.Reference, error) {
	name, err := domain.BoardName(in.Name)
	if err != nil || in.CommandID == uuid.Nil {
		return api.Reference{}, api.ErrInvalid
	}
	in.Name = name
	return boardCommand(ctx, database, auth, actor, in.CommandID, "community.addBoard", contract.CommunityBoardCreated, in, func(ctx context.Context) (commands.Result, error) {
		board, err := store.InsertBoard(ctx, in.Name)
		return commands.Result{ID: board.ID, Revision: 1}, err
	})
}

func EditBoard(ctx context.Context, database *db.Database, auth Owner, store BoardStore, actor identity.Actor, id uuid.UUID, in api.EditBoard) (api.Reference, error) {
	name, err := domain.BoardName(in.Name)
	if err != nil || in.CommandID == uuid.Nil || id == uuid.Nil || in.ExpectedRevision < 1 {
		return api.Reference{}, api.ErrInvalid
	}
	in.Name = name
	// Include the path parameter to prevent replay against another board.
	payload := struct {
		ID    uuid.UUID
		Input api.EditBoard
	}{id, in}
	return boardCommand(ctx, database, auth, actor, in.CommandID, "community.editBoard", contract.CommunityBoardChanged, payload, func(ctx context.Context) (commands.Result, error) {
		ref, err := store.UpdateBoard(ctx, id, in)
		return commands.Result{ID: ref.ID, Revision: ref.Revision}, err
	})
}

func boardCommand(ctx context.Context, database *db.Database, auth Owner, actor identity.Actor, id uuid.UUID, operation string, event contract.Name, payload any, apply commands.Apply) (api.Reference, error) {
	if !actor.Is(identity.Admin) {
		return api.Reference{}, identity.ErrForbidden
	}
	key := commands.Key{Actor: audit.Actor{Kind: string(actor.Kind), ID: actor.ID}, Operation: operation, ID: id}
	ref, err := commands.Execute(ctx, database, key, payload, event, func(ctx context.Context) error { return auth.RequireOwner(ctx, actor) }, apply)
	if errors.Is(err, commands.ErrConflict) {
		return api.Reference{}, api.ErrConflict
	}
	return api.Reference{ID: ref.ID, Revision: ref.Revision}, err
}
