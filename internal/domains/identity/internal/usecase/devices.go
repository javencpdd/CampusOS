package usecase

import (
	"context"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
	"github.com/google/uuid"
)

func (s Personal) List(ctx context.Context, a api.Actor) (api.Devices, error) {
	if !a.Is(api.User) {
		return api.Devices{}, api.ErrForbidden
	}
	var devices api.Devices
	err := s.DB.Within(ctx, func(tx context.Context) error {
		p, err := s.Store.PersonalPolicy(tx)
		if err != nil {
			return err
		}
		if err = Current(tx, s.Store, a); err != nil {
			return err
		}
		devices, err = s.Store.Devices(tx, a, p)
		return err
	})
	return devices, err
}

func (s Personal) member(ctx context.Context, a api.Actor) (domain.PersonalPolicy, error) {
	p, err := s.Store.PersonalPolicy(ctx)
	if err != nil {
		return p, err
	}
	if !p.Enabled || !a.Is(api.User) {
		return p, api.ErrForbidden
	}
	if err = s.Store.LockPersonalAccount(ctx, a.ID); err != nil {
		return p, err
	}
	return p, Current(ctx, s.Store, a)
}

func (s Personal) Issue(ctx context.Context, a api.Actor, in api.IssueDevice) (api.DeviceSecret, error) {
	var err error
	if !a.Is(api.User) || in.CommandID == uuid.Nil || in.Days < 1 || in.Days > 90 {
		return api.DeviceSecret{}, api.ErrInvalid
	}
	if in.Label, err = domain.DeviceLabel(in.Label); err != nil {
		return api.DeviceSecret{}, err
	}
	if in.Authorization, err = domain.NormalizeAccess(in.Authorization); err != nil {
		return api.DeviceSecret{}, err
	}
	if err = s.reauthenticate(ctx, a, in.Password); err != nil {
		return api.DeviceSecret{}, err
	}
	in.Password = ""
	var secret api.DeviceSecret
	var p domain.PersonalPolicy
	_, err = s.command(ctx, a, in.CommandID, "issueDevice", contract.IdentityDeviceIssued, in, func(tx context.Context) error {
		var e error
		p, e = s.member(tx, a)
		return e
	}, func(tx context.Context) (api.RoleVersion, error) {
		proof, raw := domain.NewProof(uuid.New(), true)
		created, e := s.Store.InsertDevice(tx, a, p, in, proof)
		if e == nil {
			secret = created
			secret.Key = raw
		}
		return api.RoleVersion{ID: created.ID, Revision: created.Revision}, e
	})
	if err != nil {
		return api.DeviceSecret{}, err
	}
	if secret.Key == "" {
		return api.DeviceSecret{}, api.ErrConflict
	}
	return secret, nil
}

func (s Personal) Rotate(ctx context.Context, a api.Actor, id uuid.UUID, in api.RotateDevice) (api.DeviceSecret, error) {
	if !a.Is(api.User) || id == uuid.Nil || in.CommandID == uuid.Nil || in.ExpectedRevision < 1 {
		return api.DeviceSecret{}, api.ErrInvalid
	}
	if err := s.reauthenticate(ctx, a, in.Password); err != nil {
		return api.DeviceSecret{}, err
	}
	in.Password = ""
	var secret api.DeviceSecret
	var p domain.PersonalPolicy
	_, err := s.command(ctx, a, in.CommandID, "rotateDevice", contract.IdentityDeviceRotated, struct {
		ID       uuid.UUID
		Expected int64
	}{id, in.ExpectedRevision}, func(tx context.Context) error {
		var e error
		p, e = s.member(tx, a)
		return e
	}, func(tx context.Context) (api.RoleVersion, error) {
		proof, raw := domain.NewProof(id, true)
		updated, e := s.Store.RotateDevice(tx, a, p, in.ExpectedRevision, proof)
		if e == nil {
			secret = updated
			secret.Key = raw
		}
		return api.RoleVersion{ID: updated.ID, Revision: updated.Revision}, e
	})
	if err != nil {
		return api.DeviceSecret{}, err
	}
	if secret.Key == "" {
		return api.DeviceSecret{}, api.ErrConflict
	}
	return secret, nil
}

func (s Personal) remove(ctx context.Context, a api.Actor, device uuid.UUID) error {
	rev, err := s.Store.RemoveDevice(ctx, a.ID, device)
	if err != nil || rev == 0 {
		return err
	}
	return s.record(ctx, a, "revokeDevice", contract.IdentityDeviceRevoked, device, rev)
}

func (s Personal) Remove(ctx context.Context, a api.Actor, id uuid.UUID) error {
	if !a.Is(api.User) || id == uuid.Nil {
		return api.ErrForbidden
	}
	return s.DB.Within(ctx, func(tx context.Context) error {
		if err := Current(tx, s.Store, a); err != nil {
			return err
		}
		return s.remove(tx, a, id)
	})
}

func (s Personal) RevokeAll(ctx context.Context, a api.Actor, in api.RevokeAll) (api.RoleVersion, error) {
	if !a.Is(api.User) {
		return api.RoleVersion{}, api.ErrForbidden
	}
	return s.command(ctx, a, in.CommandID, "revokeDevices", contract.IdentityPersonalRevoked, in,
		func(tx context.Context) error {
			if err := s.Store.LockPersonalAccount(tx, a.ID); err != nil {
				return err
			}
			return Current(tx, s.Store, a)
		}, func(tx context.Context) (api.RoleVersion, error) { return s.Store.RevokePersonal(tx, a.ID) })
}

func (s Personal) Exchange(ctx context.Context, a api.Actor, in api.Exchange) (api.AccessToken, error) {
	if in.GrantID == uuid.Nil || in.CommandID == uuid.Nil || a.Personal == nil {
		return api.AccessToken{}, api.ErrInvalid
	}
	auth, err := domain.NormalizeAccess(in.Authorization)
	if err != nil {
		return api.AccessToken{}, err
	}
	if !domain.Subset(auth, a.Personal.Authorization) {
		return api.AccessToken{}, api.ErrForbidden
	}
	in.Authorization = auth
	var out api.AccessToken
	_, err = s.command(ctx, a, in.CommandID, "exchangeToken", contract.IdentityGrantIssued,
		struct {
			Device   uuid.UUID
			Revision int64
			Input    api.Exchange
		}{a.Personal.DeviceID, a.Personal.KeyRevision, in},
		func(tx context.Context) error { _, e := s.check(tx, a, true, api.PersonalExchange); return e },
		func(tx context.Context) (api.RoleVersion, error) {
			proof, raw := domain.NewProof(uuid.New(), false)
			expires, e := s.Store.MintToken(tx, a, in, proof)
			if e == nil {
				out = api.AccessToken{AccessToken: raw, ExpiresAt: expires}
			}
			return api.RoleVersion{ID: proof.ID, Revision: 1}, e
		})
	if err != nil {
		return api.AccessToken{}, err
	}
	if out.AccessToken == "" {
		return api.AccessToken{}, api.ErrConflict
	}
	return out, nil
}

func (s Personal) Forget(ctx context.Context, a api.Actor) error {
	return s.DB.Within(ctx, func(tx context.Context) error {
		if _, err := s.check(tx, a, true, api.PersonalForget); err != nil {
			return err
		}
		return s.remove(tx, a, a.Personal.DeviceID)
	})
}

func (s Personal) RevokeGrant(ctx context.Context, a api.Actor, id uuid.UUID) error {
	if id == uuid.Nil {
		return api.ErrInvalid
	}
	return s.DB.Within(ctx, func(tx context.Context) error {
		if _, err := s.check(tx, a, true, api.PersonalRevoke); err != nil {
			return err
		}
		ref, err := s.Store.RemoveGrant(tx, a.Personal.DeviceID, id)
		if err != nil || ref == uuid.Nil {
			return err
		}
		return s.record(tx, a, "revokeGrant", contract.IdentityGrantRevoked, ref, 1)
	})
}

// A trusted host needs the exact granted object IDs before it can ask for
// a narrower token. Do not expose any profile, label, login or site content.
func (s Personal) DeviceAccess(ctx context.Context, a api.Actor) (api.Authorization, error) {
	var result api.Authorization
	err := s.DB.Within(ctx, func(tx context.Context) error {
		if _, err := s.check(tx, a, true, api.PersonalInspect); err != nil {
			return err
		}
		result = a.Personal.Authorization
		return nil
	})
	return result, err
}
