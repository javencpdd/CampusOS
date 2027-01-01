package usecase

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/platform/observability/trace"
)

type PersonalStore interface {
	authority
	PersonalPolicy(context.Context) (domain.PersonalPolicy, error)
	UpdatePersonal(context.Context, api.PersonalUpdate) (api.RoleVersion, error)
	PersonalStats(context.Context, domain.PersonalPolicy) (api.PersonalSettings, error)
	PersonalActor(context.Context, domain.PersonalPolicy, uuid.UUID, bool, *domain.Proof, bool) (api.Actor, error)
	ChargePersonal(context.Context, domain.PersonalPolicy, api.Actor, string, string, bool) (bool, error)
	ExpirePersonal(context.Context) error
	BeginDownload(context.Context, api.Actor, domain.PersonalPolicy, uuid.UUID, int64) (bool, error)
	CheckDownload(context.Context, api.Actor, uuid.UUID) error
	EndDownload(context.Context, uuid.UUID) error
	Devices(context.Context, api.Actor, domain.PersonalPolicy) (api.Devices, error)
	SessionPassword(context.Context, api.Actor) ([]byte, error)
	ReserveVerification(context.Context, uuid.UUID) error
	LockPersonalAccount(context.Context, uuid.UUID) error
	InsertDevice(context.Context, api.Actor, domain.PersonalPolicy, api.IssueDevice, domain.Proof) (api.DeviceSecret, error)
	RotateDevice(context.Context, api.Actor, domain.PersonalPolicy, int64, domain.Proof) (api.DeviceSecret, error)
	RemoveDevice(context.Context, uuid.UUID, uuid.UUID) (int64, error)
	RevokePersonal(context.Context, uuid.UUID) (api.RoleVersion, error)
	MintToken(context.Context, api.Actor, api.Exchange, domain.Proof) (time.Time, error)
	RemoveGrant(context.Context, uuid.UUID, uuid.UUID) (uuid.UUID, error)
}

type Personal struct {
	DB    *db.Database
	Store PersonalStore
	Slots chan struct{}
}

// Password hashing never holds a connection or lock. A subsequent session
// check in the command transaction also verifies the account revision.
func (s Personal) reauthenticate(ctx context.Context, a api.Actor, password string) error {
	if a.SessionID == uuid.Nil || a.Personal != nil || !domain.ValidPassword(password) {
		return api.ErrForbidden
	}
	select {
	case s.Slots <- struct{}{}:
		defer func() { <-s.Slots }()
	default:
		return api.ErrPersonalLimit
	}
	if err := s.Store.ReserveVerification(ctx, a.ID); err != nil {
		return err
	}
	hash, err := s.Store.SessionPassword(ctx, a)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil {
		return api.ErrForbidden
	}
	return nil
}

func (s Personal) command(ctx context.Context, a api.Actor, cmd uuid.UUID, op string, kind contract.Name, input any, check commands.Check, apply func(context.Context) (api.RoleVersion, error)) (api.RoleVersion, error) {
	key := commands.Key{Actor: audit.Actor{Kind: string(a.Kind), ID: a.ID}, ID: cmd, Operation: "identity." + op}
	result, err := commands.Execute(ctx, s.DB, key, input, kind, check, func(tx context.Context) (commands.Result, error) {
		v, err := apply(tx)
		return commands.Result{ID: v.ID, Revision: v.Revision}, err
	})
	if errors.Is(err, commands.ErrConflict) {
		err = api.ErrConflict
	}
	if errors.Is(err, commands.ErrInvalid) {
		err = api.ErrInvalid
	}
	return api.RoleVersion{ID: result.ID, Revision: result.Revision}, err
}

func (s Personal) record(ctx context.Context, a api.Actor, op string, event contract.Name, id uuid.UUID, revision int64) error {
	q := s.DB.SQL(ctx)
	if err := audit.Record(ctx, q, audit.Actor{Kind: string(a.Kind), ID: a.ID}, "identity."+op, id, revision); err != nil {
		return err
	}
	return events.Append(ctx, q, event, id, revision, trace.Correlation(ctx))
}

func (s Personal) Resolve(ctx context.Context, raw, action, operation, method string) (api.Actor, error) {
	proof, err := domain.ParseProof(raw, api.IsDeviceAction(action))
	if err != nil {
		return api.Actor{}, err
	}
	var a api.Actor
	var rejection error
	err = s.DB.Within(ctx, func(tx context.Context) error {
		policy, err := s.Store.PersonalPolicy(tx)
		if err != nil {
			return err
		}
		a, err = s.Store.PersonalActor(tx, policy, proof.ID, proof.Device, &proof, false)
		if err != nil {
			return err
		}
		a.Personal.Action = action
		denied := !proof.Device && !domain.AllowsAction(a.Personal.Authorization, action)
		class := "write"
		if method == "GET" {
			class = "read"
		}
		if operation == "knowledge.personalSearch" || operation == "community.personalCampus" {
			class = "search"
		}
		exceeded, err := s.Store.ChargePersonal(tx, policy, a, operation, class, denied)
		if err != nil {
			return err
		}
		// Denials commit their usage. A rate limit must not prevent emergency
		// device or grant revocation by the legitimate key holder.
		if denied {
			rejection = api.ErrForbidden
		} else if exceeded {
			rejection = api.ErrPersonalLimit
		}
		return nil
	})
	if err != nil {
		return api.Actor{}, err
	}
	if rejection != nil {
		return api.Actor{}, rejection
	}
	return a, nil
}

func (s Personal) check(ctx context.Context, a api.Actor, device bool, actions ...string) (domain.PersonalPolicy, error) {
	access := a.Personal
	if access == nil || !a.Is(api.User) || a.SessionID != uuid.Nil || access.DeviceID == uuid.Nil ||
		device != (access.TokenID == uuid.Nil) || device != api.IsDeviceAction(access.Action) {
		return domain.PersonalPolicy{}, api.ErrUnauthenticated
	}
	if len(actions) == 0 || !slices.Contains(actions, access.Action) {
		return domain.PersonalPolicy{}, api.ErrForbidden
	}
	p, err := s.Store.PersonalPolicy(ctx)
	if err != nil {
		return p, err
	}
	id := access.TokenID
	if device {
		id = access.DeviceID
	}
	verified, err := s.Store.PersonalActor(ctx, p, id, device, nil, access.Action == api.ProfileWrite)
	if err != nil {
		return p, err
	}
	v := verified.Personal
	if verified.ID != a.ID || verified.Revision != a.Revision || v.DeviceID != access.DeviceID || v.KeyRevision != access.KeyRevision ||
		v.GrantID != access.GrantID || v.GrantRef != access.GrantRef || !access.ExpiresAt.Equal(v.ExpiresAt) ||
		!domain.SameAccess(access.Authorization, v.Authorization) {
		return p, api.ErrUnauthenticated
	}
	if !device && !domain.AllowsAction(v.Authorization, access.Action) {
		return p, api.ErrForbidden
	}
	return p, nil
}

func (s Personal) Check(ctx context.Context, a api.Actor, actions ...string) error {
	_, err := s.check(ctx, a, false, actions...)
	return err
}

func (s Personal) Session(ctx context.Context, a api.Actor) (api.PersonalSessionInfo, error) {
	var out api.PersonalSessionInfo
	err := s.DB.Within(ctx, func(tx context.Context) error {
		p, err := s.check(tx, a, false, api.PersonalSession)
		if err != nil {
			return err
		}
		v := a.Personal
		out = api.PersonalSessionInfo{Authorization: v.Authorization, Version: "v1", SiteID: p.ID, AccountID: a.ID, DeviceID: v.DeviceID, GrantID: v.GrantID, ExpiresAt: v.ExpiresAt}
		return nil
	})
	return out, err
}

func (s Personal) Worker(ctx context.Context) {
	timer := time.NewTicker(time.Minute)
	defer timer.Stop()
	for {
		job, stop := context.WithTimeout(ctx, 5*time.Second)
		err := s.DB.Within(job, s.Store.ExpirePersonal)
		stop()
		if err != nil && ctx.Err() == nil {
			slog.Warn("personal credential cleanup postponed")
		}
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
	}
}
