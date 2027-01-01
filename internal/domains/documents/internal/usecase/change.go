package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/documents/api"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
)

func translate(err error) error {
	switch {
	case errors.Is(err, commands.ErrConflict), errors.Is(err, assets.ErrConflict):
		return api.ErrConflict
	case errors.Is(err, assets.ErrNotFound):
		return api.ErrHidden
	case errors.Is(err, assets.ErrInvalid), errors.Is(err, commands.ErrInvalid):
		return api.ErrInvalid
	}
	return err
}

func (s Service) current(ctx context.Context, a identity.Actor) error {
	if !a.Is(identity.User) {
		return identity.ErrForbidden
	}
	return s.Users.CheckSession(ctx, a)
}

func (s Service) Create(ctx context.Context, a identity.Actor, in api.Create) (api.Reference, error) {
	return s.create(ctx, a, in, false)
}
func (s Service) PersonalCreate(ctx context.Context, a identity.Actor, in api.Create) (api.Reference, error) {
	return s.create(ctx, a, in, true)
}
func (s Service) create(ctx context.Context, a identity.Actor, in api.Create, personal bool) (api.Reference, error) {
	title, err := domain.Title(in.Title)
	if err != nil || in.CommandID == uuid.Nil {
		return api.Reference{}, api.ErrInvalid
	}
	in.Title = title
	key := commands.Key{Actor: audit.Actor{ID: a.ID, Kind: string(a.Kind)}, ID: in.CommandID, Operation: "documents.create"}
	if personal {
		if a.Personal == nil {
			return api.Reference{}, identity.ErrUnauthenticated
		}
		key.Namespace = a.Personal.GrantRef
	}
	out, err := commands.Execute(ctx, s.DB, key, in, contract.DocumentsItemCreated, func(ctx context.Context) error {
		if personal {
			if err := s.Users.CheckPersonal(ctx, a, identity.FilesWrite); err != nil {
				return err
			}
			if !a.Personal.Resources.CreateDocuments {
				return identity.ErrForbidden
			}
			return nil
		}
		return s.current(ctx, a)
	}, func(ctx context.Context) (commands.Result, error) {
		id := uuid.New()
		h := domain.Head{Reference: api.Reference{ID: id, Revision: 1}, Title: title, Current: 1, Last: 1}
		if personal {
			h.Creator = a.Personal.GrantRef
		}
		if err := s.Store.Create(ctx, a.ID, h); err != nil {
			return commands.Result{}, err
		}
		if err := s.attach(ctx, a, h, in.File, personal, true); err != nil {
			return commands.Result{}, err
		}
		return commands.Result{ID: id, Revision: 1}, nil
	})
	return api.Reference(out), translate(err)
}

func (s Service) attach(ctx context.Context, a identity.Actor, h domain.Head, file assets.Version, personal, creating bool) error {
	if file.ID == uuid.Nil || file.Revision < 1 {
		return api.ErrInvalid
	}
	v := domain.Version{BindingID: uuid.New(), ObjectID: file.ID}
	var meta assets.Metadata
	var err error
	if personal {
		meta, err = s.Library.BindPersonal(ctx, a, v.Binding(), file.Revision, h.ID, creating)
	} else {
		meta, err = s.Library.Bind(ctx, a, v.Binding(), file.Revision)
	}
	if err != nil {
		return err
	}
	v.File = api.File{Number: h.Last, Name: meta.Name, MediaType: meta.MediaType, Size: meta.Size}
	return s.Store.Insert(ctx, h.ID, v)
}

type mutation struct {
	api.Change
	operation                string
	event                    contract.Name
	input                    any
	inTrash, purge, personal bool
	apply                    func(context.Context, *domain.Head) error
}

// Ownership cannot be transferred. A replay is scoped to the same actor and
// payload. Purge can return its original receipt even after removing the row.
func (s Service) change(ctx context.Context, a identity.Actor, id uuid.UUID, op mutation) (api.Reference, error) {
	if id == uuid.Nil || op.CommandID == uuid.Nil || op.ExpectedRevision < 1 {
		return api.Reference{}, api.ErrInvalid
	}
	key := commands.Key{Actor: audit.Actor{ID: a.ID, Kind: string(a.Kind)}, ID: op.CommandID, Operation: "documents." + op.operation}
	payload := struct {
		ID    uuid.UUID
		Input any
	}{id, op.input}
	if op.personal {
		if a.Personal == nil {
			return api.Reference{}, identity.ErrUnauthenticated
		}
		key.Namespace = a.Personal.GrantRef
	}
	var h domain.Head
	out, err := commands.Execute(ctx, s.DB, key, payload, op.event, func(ctx context.Context) error {
		if op.personal {
			if err := s.Users.CheckPersonal(ctx, a, identity.FilesWrite); err != nil {
				return err
			}
		} else if err := s.current(ctx, a); err != nil {
			return err
		}
		var err error
		h, err = s.Store.Lock(ctx, a.ID, id, true)
		if err == nil && op.personal && !permitted(a, h) {
			return api.ErrHidden
		}
		if op.purge && errors.Is(err, api.ErrHidden) {
			return nil
		}
		return err
	}, func(ctx context.Context) (commands.Result, error) {
		if h.ID == uuid.Nil {
			return commands.Result{}, api.ErrHidden
		}
		if err := h.Require(op.Change, op.inTrash); err != nil {
			return commands.Result{}, err
		}
		if err := op.apply(ctx, &h); err != nil {
			return commands.Result{}, err
		}
		h.Revision++
		if !op.purge {
			if err := s.Store.Update(ctx, h); err != nil {
				return commands.Result{}, err
			}
		}
		return commands.Result{ID: h.ID, Revision: h.Revision}, nil
	})
	return api.Reference(out), translate(err)
}

func (s Service) Rename(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Rename) (api.Reference, error) {
	return s.rename(ctx, a, id, in, false)
}
func (s Service) PersonalRename(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Rename) (api.Reference, error) {
	return s.rename(ctx, a, id, in, true)
}
func (s Service) rename(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Rename, personal bool) (api.Reference, error) {
	title, err := domain.Title(in.Title)
	if err != nil {
		return api.Reference{}, err
	}
	in.Title = title
	return s.change(ctx, a, id, mutation{personal: personal, Change: in.Change, operation: "rename", event: contract.DocumentsItemRenamed, input: in, apply: func(_ context.Context, h *domain.Head) error {
		if h.Title == title {
			return api.ErrConflict
		}
		h.Title = title
		return nil
	}})
}

func (s Service) Replace(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Replace) (api.Reference, error) {
	return s.replace(ctx, a, id, in, false)
}
func (s Service) PersonalReplace(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Replace) (api.Reference, error) {
	return s.replace(ctx, a, id, in, true)
}
func (s Service) replace(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Replace, personal bool) (api.Reference, error) {
	return s.change(ctx, a, id, mutation{personal: personal, Change: in.Change, operation: "replace", event: contract.DocumentsVersionAdded, input: in, apply: func(ctx context.Context, h *domain.Head) error {
		h.Last++
		h.Current = h.Last
		return s.attach(ctx, a, *h, in.File, personal, false)
	}})
}
