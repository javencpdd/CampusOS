package usecase

import (
	"context"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/internal/domains/appearance/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/sdk/theme"
)

type Packs interface {
	Edition(context.Context, uuid.UUID, int64, bool) (theme.Pack, error)
	Console(context.Context) (api.Selected, error)
	History(context.Context, uuid.UUID, int64) (api.History, error)
	Draft(context.Context, uuid.UUID) (api.Draft, error)
	SaveDraft(context.Context, uuid.UUID, uuid.UUID, api.SaveDraft) (api.Reference, error)
	ClearDraft(context.Context, uuid.UUID, int64) (api.Reference, error)
	Install(context.Context, uuid.UUID, uuid.UUID, api.Install) (api.Reference, error)
	Change(context.Context, uuid.UUID, api.Change) (api.Reference, error)
	RequireTarget(context.Context, uuid.UUID, string) error
	Select(context.Context, uuid.UUID, api.Select) (api.Reference, error)
}

func ownerRead[T any](ctx context.Context, s Service, a identity.Actor, read func(context.Context) (T, error)) (T, error) {
	var v T
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		var err error
		v, err = read(ctx)
		return err
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return v, nil
}

func (s Service) Console(ctx context.Context, a identity.Actor) (api.Selected, error) {
	if !a.Is(identity.Admin) {
		return api.Selected{}, identity.ErrForbidden
	}
	var out api.Selected
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.CheckSession(ctx, a); err != nil {
			return err
		}
		var err error
		out, err = s.Store.Console(ctx)
		return err
	})
	if err != nil {
		return api.Selected{}, err
	}
	return out, nil
}
func (s Service) Inspect(ctx context.Context, a identity.Actor, in api.Inspect) (theme.Pack, error) {
	if err := s.Accounts.RequireOwner(ctx, a); err != nil {
		return theme.Pack{}, err
	}
	p, err := theme.Parse([]byte(in.Source))
	if err != nil {
		return theme.Pack{}, api.ErrInvalid
	}
	return p, nil
}

func edition(in api.EditionQuery) (uuid.UUID, int64, error) {
	id, err := domain.ID(in.ThemeID)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, 0, api.ErrInvalid
	}
	rev, err := domain.Positive(in.Revision)
	return id, rev, err
}
func (s Service) Published(ctx context.Context, in api.EditionQuery) (theme.Pack, error) {
	id, rev, err := edition(in)
	if err != nil {
		return theme.Pack{}, err
	}
	return s.Store.Edition(ctx, id, rev, true)
}
func (s Service) Export(ctx context.Context, a identity.Actor, in api.EditionQuery) (theme.Pack, error) {
	id, rev, err := edition(in)
	if err != nil {
		return theme.Pack{}, err
	}
	return ownerRead(ctx, s, a, func(ctx context.Context) (theme.Pack, error) {
		return s.Store.Edition(ctx, id, rev, false)
	})
}
func (s Service) History(ctx context.Context, a identity.Actor, in api.HistoryQuery) (api.History, error) {
	id, err := domain.ID(in.ThemeID)
	if err != nil || id == uuid.Nil {
		return api.History{}, api.ErrInvalid
	}
	var before int64
	if in.Before != "" {
		before, err = domain.Positive(in.Before)
		if err != nil {
			return api.History{}, err
		}
	}
	return ownerRead(ctx, s, a, func(ctx context.Context) (api.History, error) { return s.Store.History(ctx, id, before) })
}
func (s Service) Draft(ctx context.Context, a identity.Actor) (api.Draft, error) {
	return ownerRead(ctx, s, a, func(ctx context.Context) (api.Draft, error) { return s.Store.Draft(ctx, a.ID) })
}
func (s Service) SaveDraft(ctx context.Context, a identity.Actor, in api.SaveDraft) (api.Reference, error) {
	id, err := domain.ValidateEdit(in.Edit)
	if err != nil || in.CommandID == uuid.Nil || in.ExpectedRevision < 0 {
		return api.Reference{}, api.ErrInvalid
	}
	return s.execute(ctx, a, "appearance.saveDraft", in.CommandID, in, contract.AppearanceDraftChanged, func(ctx context.Context) (api.Reference, error) {
		return s.Store.SaveDraft(ctx, a.ID, id, in)
	})
}
func (s Service) Discard(ctx context.Context, a identity.Actor, in api.DraftKey) (api.Reference, error) {
	if in.CommandID == uuid.Nil || in.ExpectedRevision < 1 {
		return api.Reference{}, api.ErrInvalid
	}
	return s.execute(ctx, a, "appearance.discard", in.CommandID, in, contract.AppearanceDraftChanged, func(ctx context.Context) (api.Reference, error) {
		return s.Store.ClearDraft(ctx, a.ID, in.ExpectedRevision)
	})
}
func (s Service) Install(ctx context.Context, a identity.Actor, in api.Install) (api.Reference, error) {
	id, err := domain.ValidateEdit(in.Edit)
	if err != nil || in.CommandID == uuid.Nil || in.DraftRevision < 0 {
		return api.Reference{}, api.ErrInvalid
	}
	return s.execute(ctx, a, "appearance.install", in.CommandID, in, contract.AppearanceThemePublished, func(ctx context.Context) (api.Reference, error) {
		return s.Store.Install(ctx, a.ID, id, in)
	})
}
func (s Service) Change(ctx context.Context, a identity.Actor, in api.Change) (api.Reference, error) {
	id, err := domain.ValidateChange(in)
	if err != nil {
		return api.Reference{}, err
	}
	event := contract.AppearanceThemePublished
	if in.Action == "remove" {
		event = contract.AppearanceThemeRemoved
	}
	if in.Action == "disable" {
		event = contract.AppearanceThemeDisabled
	}
	return s.execute(ctx, a, "appearance.change", in.CommandID, in, event, func(ctx context.Context) (api.Reference, error) {
		return s.Store.Change(ctx, id, in)
	})
}

func (s Service) Select(ctx context.Context, a identity.Actor, in api.Select) (api.Reference, error) {
	id, err := domain.ID(in.ThemeID)
	if err != nil || in.ExpectedRevision < 1 || in.CommandID == uuid.Nil ||
		(in.Target != theme.Admin && in.Target != theme.Space && in.Target != theme.Web) {
		return api.Reference{}, api.ErrInvalid
	}
	return s.execute(ctx, a, "appearance.select", in.CommandID, in, contract.AppearanceSiteUpdated, func(ctx context.Context) (api.Reference, error) {
		if id != uuid.Nil {
			if err := s.Store.RequireTarget(ctx, id, in.Target); err != nil {
				return api.Reference{}, err
			}
		}
		return s.Store.Select(ctx, id, in)
	})
}
