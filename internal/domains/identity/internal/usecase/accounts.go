package usecase

import (
	"context"
	"crypto/sha256"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
)

type Accounts interface {
	InsertAccount(context.Context, api.Kind, string, string, string) (api.Account, error)
}

type registrationStore interface {
	Accounts
	authority
	registrationChallenges
	RegistrationPolicy(context.Context) (api.RegistrationSettings, error)
	UpdateRegistration(context.Context, api.RegistrationUpdate) (api.RoleVersion, error)
	RegistrationMailActive(context.Context, uuid.UUID) (bool, error)
	ChangeContact(context.Context, uuid.UUID, string) error
	RedeemRegistration(context.Context, domain.RegistrationChallenge) error
}

// Complete expensive password work before acquiring the write transaction.
type prepared struct {
	kind              api.Kind
	login, name, hash string
}

func prepare(ctx context.Context, in api.CreateAccount) (prepared, error) {
	in, err := domain.NormalizeAccount(in)
	if err != nil {
		return prepared{}, err
	}
	if err = ctx.Err(); err != nil {
		return prepared{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return prepared{}, err
	}
	return prepared{in.Kind, in.Login, in.DisplayName, string(hash)}, nil
}
func (p prepared) insert(ctx context.Context, store Accounts) (api.Account, error) {
	return store.InsertAccount(ctx, p.kind, p.login, p.name, p.hash)
}

func CreateAccount(ctx context.Context, store Accounts, in api.CreateAccount) (api.Account, error) {
	p, err := prepare(ctx, in)
	if err != nil {
		return api.Account{}, err
	}
	return p.insert(ctx, store)
}

func (s Registration) SignUp(ctx context.Context, in api.RegistrationRequest, previous string) (api.Session, error) {
	policy, err := s.available(ctx, false)
	if err != nil {
		return api.Session{}, err
	}
	requireEmail := policy.Mode == "email"
	var address string
	var proof domain.RegistrationChallenge
	if requireEmail {
		address, err = domain.Mailbox(in.Address)
		if err != nil {
			return api.Session{}, err
		}
		token, err := domain.TokenDigest(in.Code)
		if err != nil {
			return api.Session{}, api.ErrInvalid
		}
		proof = domain.RegistrationChallenge{Token: token, Address: sha256.Sum256([]byte(address))}
	} else if in.Address != "" || in.Code != "" {
		return api.Session{}, api.ErrInvalid
	}
	// A stalled mail probe must not occupy any of the slots shared with
	// existing members signing in. Only password work needs this limit.
	select {
	case s.PasswordSlots <- struct{}{}:
	default:
		return api.Session{}, api.ErrLimited
	}
	p, err := prepare(ctx, api.CreateAccount{Kind: api.User, Login: in.Login, DisplayName: in.DisplayName, Password: in.Password})
	<-s.PasswordSlots
	if err != nil {
		return api.Session{}, err
	}
	var session api.Session
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.recheck(ctx, policy); err != nil {
			return err
		}
		if requireEmail {
			if err := s.Store.RedeemRegistration(ctx, proof); err != nil {
				return err
			}
		}
		a, err := p.insert(ctx, s.Store)
		if err != nil {
			return err
		}
		if requireEmail {
			if err := s.Store.ChangeContact(ctx, a.ID, address); err != nil {
				return err
			}
		}
		session, err = issueReplacing(ctx, s.Store, a.Actor, previous)
		if err != nil {
			return err
		}
		return audit.Record(ctx, s.DB.SQL(ctx), audit.Actor{Kind: string(api.User), ID: a.ID}, "identity.signUp", a.ID, a.Revision)
	})
	if err != nil {
		return api.Session{}, err
	}
	return session, nil
}
