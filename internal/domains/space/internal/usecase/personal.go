package usecase

import (
	"context"
	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/space/api"
	"github.com/campusos/CampusOS/internal/domains/space/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
)

func (s Service) PersonalProfile(ctx context.Context, a identity.Actor) (api.PersonalProfile, error) {
	var out api.PersonalProfile
	err := s.DB.Within(ctx, func(tx context.Context) error {
		if err := s.Users.CheckPersonal(tx, a, identity.ProfileRead); err != nil {
			return err
		}
		p, err := s.Store.My(tx, a.ID, false)
		if err != nil {
			return err
		}
		names, err := s.Users.DisplayNames(tx, []uuid.UUID{a.ID})
		if err != nil {
			return err
		}
		if names[a.ID] == "" {
			return api.ErrHidden
		}
		out = api.PersonalProfile{Revision: p.Revision, Bio: p.Bio, DisplayName: names[a.ID]}
		return nil
	})
	return out, err
}

func (s Service) PatchProfile(ctx context.Context, a identity.Actor, in api.PatchProfile) (api.Reference, error) {
	if a.Personal == nil {
		return api.Reference{}, identity.ErrUnauthenticated
	}
	if in.CommandID == uuid.Nil || in.ExpectedRevision < 0 || in.ExpectedRevision >= 1<<53-1 || in.DisplayName == nil && in.Bio == nil {
		return api.Reference{}, api.ErrInvalid
	}
	key := commands.Key{Actor: audit.Actor{Kind: "user", ID: a.ID}, ID: in.CommandID, Operation: "space.personalProfile", Namespace: a.Personal.GrantRef}
	result, err := commands.Execute(ctx, s.DB, key, in, contract.SpaceProfileChanged,
		func(tx context.Context) error { return s.Users.CheckPersonal(tx, a, identity.ProfileWrite) },
		func(tx context.Context) (commands.Result, error) {
			p, err := s.Store.My(tx, a.ID, true)
			if err != nil {
				return commands.Result{}, err
			}
			if p.Revision != in.ExpectedRevision {
				return commands.Result{}, api.ErrConflict
			}
			if in.Bio != nil {
				bio, ok := domain.Bio(*in.Bio)
				if !ok {
					return commands.Result{}, api.ErrInvalid
				}
				p.Bio = bio
			}
			if in.DisplayName != nil {
				if err = s.Users.ChangePersonalName(tx, a, *in.DisplayName); err != nil {
					return commands.Result{}, err
				}
			}
			saved, err := s.Store.Save(tx, p)
			return commands.Result(saved), err
		})
	return api.Reference(result), translate(err)
}
