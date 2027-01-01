package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	appearance "github.com/campusos/CampusOS/internal/domains/appearance/api"
	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/space/api"
	"github.com/campusos/CampusOS/internal/domains/space/internal/avatar"
	"github.com/campusos/CampusOS/internal/domains/space/internal/domain"
)

func (s Service) My(ctx context.Context, a identity.Actor, name string) (api.Settings, error) {
	var out api.Settings
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.current(ctx, a); err != nil {
			return err
		}
		p, err := s.Store.My(ctx, a.ID, false)
		if err != nil {
			return err
		}
		out = api.Settings{Profile: p.ForOwner(name), Members: p.Members, ThemeID: p.Theme()}
		return nil
	})
	if err != nil {
		return api.Settings{}, err
	}
	return out, nil
}
func (s Service) Preference(ctx context.Context, a identity.Actor) (api.Preference, error) {
	if err := s.current(ctx, a); err != nil {
		return api.Preference{}, err
	}
	return s.Store.Preference(ctx, a.ID)
}

func (s Service) authorize(ctx context.Context, a identity.Actor, id uuid.UUID) (domain.Profile, string, error) {
	if err := s.current(ctx, a); err != nil {
		return domain.Profile{}, "", err
	}
	p, err := s.Store.Read(ctx, a.ID, id)
	if err != nil {
		return domain.Profile{}, "", err
	}
	if p.ID != id || (!p.Members && p.Owner != a.ID) {
		return domain.Profile{}, "", api.ErrHidden
	}
	names, err := s.Users.DisplayNames(ctx, []uuid.UUID{p.Owner})
	if err != nil {
		return domain.Profile{}, "", err
	}
	if names[p.Owner] == "" {
		return domain.Profile{}, "", api.ErrHidden
	}
	return p, names[p.Owner], nil
}
func (s Service) Read(ctx context.Context, a identity.Actor, id uuid.UUID) (api.Profile, error) {
	var out api.Profile
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		p, name, err := s.authorize(ctx, a, id)
		if err != nil {
			return err
		}
		out = p.Public(name)
		if saved := out.Presentation.TemplateID; saved != "" {
			id, err := uuid.Parse(saved)
			if err != nil {
				return err
			}
			if err = s.Catalog.RequireSpace(ctx, id); errors.Is(err, appearance.ErrHidden) {
				out.Presentation.TemplateID = ""
			} else if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return api.Profile{}, err
	}
	return out, nil
}
func (s Service) Avatar(ctx context.Context, a identity.Actor, ref api.Reference) ([]byte, error) {
	var f assets.Opened
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		p, _, err := s.authorize(ctx, a, ref.ID)
		if err != nil {
			return err
		}
		if p.Revision != ref.Revision || p.BindingID == uuid.Nil {
			return api.ErrHidden
		}
		f, err = s.Library.OpenBound(ctx, p.Binding())
		return err
	})
	if f.File != nil {
		defer f.File.Close()
	}
	if err != nil {
		return nil, translate(err)
	}
	return avatar.Thumbnail(f.File)
}
