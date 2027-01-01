package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	appearance "github.com/campusos/CampusOS/internal/domains/appearance/api"
	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/space/api"
	"github.com/campusos/CampusOS/internal/domains/space/internal/avatar"
	"github.com/campusos/CampusOS/internal/domains/space/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Repository interface {
	My(context.Context, uuid.UUID, bool) (domain.Profile, error)
	Read(context.Context, uuid.UUID, uuid.UUID) (domain.Profile, error)
	Preference(context.Context, uuid.UUID) (api.Preference, error)
	Save(context.Context, domain.Profile) (api.Reference, error)
}
type Service struct {
	DB      *db.Database
	Users   api.Accounts
	Store   Repository
	Library api.Library
	Catalog api.Catalog
}

func translate(err error) error {
	switch {
	case errors.Is(err, assets.ErrNotFound), errors.Is(err, appearance.ErrHidden):
		return api.ErrHidden
	case errors.Is(err, assets.ErrConflict), errors.Is(err, commands.ErrConflict):
		return api.ErrConflict
	case errors.Is(err, assets.ErrInvalid):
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
func (s Service) Save(ctx context.Context, a identity.Actor, in api.Save) (api.Reference, error) {
	u, err := domain.Prepare(in)
	if err != nil {
		return api.Reference{}, err
	}
	key := commands.Key{Actor: audit.Actor{Kind: string(a.Kind), ID: a.ID}, Operation: "space.save", ID: u.CommandID}
	result, err := commands.Execute(ctx, s.DB, key, u.Save, contract.SpaceProfileChanged, func(ctx context.Context) error {
		return s.current(ctx, a)
	}, func(ctx context.Context) (commands.Result, error) {
		p, err := s.Store.My(ctx, a.ID, true)
		if err != nil {
			return commands.Result{}, err
		}
		if u.ExpectedRevision != p.Revision {
			return commands.Result{}, api.ErrConflict
		}
		// A disabled preference may be retained while changing unrelated fields.
		if u.Theme != uuid.Nil && u.Theme != p.ThemeID {
			if err := s.Catalog.RequireActive(ctx, u.Theme); err != nil {
				return commands.Result{}, err
			}
		}
		if u.Presentation != nil {
			if u.Template != uuid.Nil && u.Presentation.TemplateID != p.Presentation.TemplateID {
				if err := s.Catalog.RequireSpace(ctx, u.Template); err != nil {
					return commands.Result{}, err
				}
			}
			p.Presentation = *u.Presentation
		}
		p.Bio, p.Members, p.ThemeID = u.Bio, u.Members, u.Theme
		if err := s.setAvatar(ctx, a, &p, u); err != nil {
			return commands.Result{}, err
		}
		saved, err := s.Store.Save(ctx, p)
		return commands.Result(saved), err
	})
	return api.Reference(result), translate(err)
}
func (s Service) setAvatar(ctx context.Context, a identity.Actor, p *domain.Profile, u domain.Update) error {
	if u.Avatar == "keep" {
		return nil
	}
	old := p.Binding()
	p.BindingID, p.ObjectID = uuid.Nil, uuid.Nil
	if u.Avatar == "replace" {
		p.BindingID, p.ObjectID = uuid.New(), u.Object
		file, err := s.Library.Bind(ctx, a, p.Binding(), u.FileRevision)
		if err != nil {
			return err
		}
		if file.Size > avatar.MaxSize || (file.MediaType != "image/jpeg" && file.MediaType != "image/png") {
			return api.ErrImage
		}
		opened, err := s.Library.OpenBound(ctx, p.Binding())
		if err != nil {
			return err
		}
		defer opened.File.Close()
		if _, err = avatar.Thumbnail(opened.File); err != nil {
			return err
		}
	}
	if old.ID != uuid.Nil {
		return s.Library.Unbind(ctx, old)
	}
	return nil
}
