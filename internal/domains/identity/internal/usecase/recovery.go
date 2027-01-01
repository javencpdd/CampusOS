package usecase

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type RecoveryStore interface {
	Current(context.Context, api.Actor) error
	RecoveryPassword(context.Context, api.Actor) ([]byte, error)
	Contact(context.Context, uuid.UUID) (string, error)
	RecoverySubject(context.Context, string) (api.Actor, error)
	LockMember(context.Context, api.Actor) error
	ChangeContact(context.Context, uuid.UUID, string) error
	ReplacePassword(context.Context, api.Actor, []byte) error
	CreateChallenge(context.Context, domain.Challenge) (time.Time, error)
	CancelChallenges(context.Context, uuid.UUID) error
	Redeem(context.Context, domain.Challenge) error
	ResetSubject(context.Context, domain.Digest) (api.Actor, error)
}

type Recovery struct {
	DB    *db.Database
	Store RecoveryStore
	Mail  api.Mailer
}

func (s Recovery) Status(ctx context.Context, a api.Actor) (api.RecoveryStatus, error) {
	if !a.Is(api.User) {
		return api.RecoveryStatus{}, api.ErrForbidden
	}
	var out api.RecoveryStatus
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Store.Current(ctx, a); err != nil {
			return err
		}
		address, err := s.Store.Contact(ctx, a.ID)
		if err != nil {
			return err
		}
		out = api.RecoveryStatus{Available: s.Mail.MailEnabled(), MaskedAddress: domain.MaskAddress(address)}
		return nil
	})
	if err != nil {
		return api.RecoveryStatus{}, err
	}
	return out, nil
}

func (s Recovery) authenticate(ctx context.Context, a api.Actor, password string) error {
	if !a.Is(api.User) || len(password) > 72 {
		return api.ErrForbidden
	}
	hash, err := s.Store.RecoveryPassword(ctx, a)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil {
		return api.ErrForbidden
	}
	return nil
}

func (s Recovery) member(ctx context.Context, a api.Actor, f func(context.Context) error) error {
	if !a.Is(api.User) {
		return api.ErrForbidden
	}
	return s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Store.LockMember(ctx, a); err != nil {
			return err
		}
		if err := s.Store.Current(ctx, a); err != nil {
			return err
		}
		return f(ctx)
	})
}

func (s Recovery) issue(ctx context.Context, a api.Actor, purpose, address string) error {
	code, digest := domain.NewToken()
	c := domain.Challenge{ID: uuid.New(), Subject: a, Purpose: purpose, Token: digest, Address: sha256.Sum256([]byte(address))}
	expires, err := s.Store.CreateChallenge(ctx, c)
	if err != nil {
		return err
	}
	return s.Mail.EnqueueMail(ctx, api.Mail{ID: c.ID, Purpose: purpose, Address: address, Code: code, ExpiresAt: expires})
}

func (s Recovery) Verify(ctx context.Context, a api.Actor, in api.VerifyAddress) error {
	if !s.Mail.MailEnabled() {
		return api.ErrForbidden
	}
	address, err := domain.Mailbox(in.Address)
	if err != nil {
		return err
	}
	if err = s.authenticate(ctx, a, in.Password); err != nil {
		return err
	}
	return s.member(ctx, a, func(ctx context.Context) error { return s.issue(ctx, a, domain.Verify, address) })
}

func (s Recovery) Confirm(ctx context.Context, a api.Actor, in api.ConfirmAddress) error {
	if !s.Mail.MailEnabled() {
		return api.ErrForbidden
	}
	address, err := domain.Mailbox(in.Address)
	if err != nil {
		return err
	}
	token, err := domain.TokenDigest(in.Code)
	if err != nil {
		return api.ErrInvalid
	}
	return s.member(ctx, a, func(ctx context.Context) error {
		c := domain.Challenge{Subject: a, Purpose: domain.Verify, Token: token, Address: sha256.Sum256([]byte(address))}
		if err := s.Store.Redeem(ctx, c); err != nil {
			return err
		}
		return s.change(ctx, a, address, "identity.verifyContact")
	})
}

func (s Recovery) Remove(ctx context.Context, a api.Actor, in api.RemoveAddress) error {
	if err := s.authenticate(ctx, a, in.Password); err != nil {
		return err
	}
	return s.member(ctx, a, func(ctx context.Context) error {
		return s.change(ctx, a, "", "identity.removeContact")
	})
}

func (s Recovery) change(ctx context.Context, a api.Actor, address, action string) error {
	if err := s.Store.ChangeContact(ctx, a.ID, address); err != nil {
		return err
	}
	if err := s.Store.CancelChallenges(ctx, a.ID); err != nil {
		return err
	}
	return audit.Record(ctx, s.DB.SQL(ctx), audit.Actor{Kind: "user", ID: a.ID}, action, a.ID, a.Revision)
}

// A guest never selects an address, account ID, role or destination. Missing
// accounts and exhausted delivery limits receive the same public response.
func (s Recovery) Recover(ctx context.Context, in api.Recover) error {
	if !s.Mail.MailEnabled() || len(in.Login) > 120 {
		return nil
	}
	login := domain.NormalizeLogin(in.Login)
	if !domain.ValidLogin(login) {
		return nil
	}
	a, err := s.Store.RecoverySubject(ctx, login)
	if err != nil || !a.Is(api.User) {
		return err
	}
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Store.LockMember(ctx, a); err != nil {
			return err
		}
		address, err := s.Store.Contact(ctx, a.ID)
		if err != nil || address == "" {
			return err
		}
		return s.issue(ctx, a, domain.Reset, address)
	})
	if errors.Is(err, api.ErrLimited) || errors.Is(err, api.ErrUnauthenticated) {
		return nil
	}
	return err
}

// Hash outside the transaction and consume only under the current account
// lock. A successful reset never issues a session.
func (s Recovery) Reset(ctx context.Context, in api.Reset) error {
	if !s.Mail.MailEnabled() || !domain.ValidPassword(in.Password) {
		return api.ErrInvalid
	}
	token, err := domain.TokenDigest(in.Code)
	if err != nil {
		return api.ErrInvalid
	}
	a, err := s.Store.ResetSubject(ctx, token)
	if err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.DB.Within(ctx, func(ctx context.Context) error {
		err := s.Store.LockMember(ctx, a)
		if errors.Is(err, api.ErrUnauthenticated) {
			return api.ErrInvalid
		}
		if err != nil {
			return err
		}
		address, err := s.Store.Contact(ctx, a.ID)
		if err != nil {
			return err
		}
		if address == "" {
			return api.ErrInvalid
		}
		c := domain.Challenge{Subject: a, Purpose: domain.Reset, Token: token, Address: sha256.Sum256([]byte(address))}
		if err := s.Store.Redeem(ctx, c); err != nil {
			return err
		}
		if err := s.Store.ReplacePassword(ctx, a, hash); err != nil {
			return err
		}
		if err := s.Store.CancelChallenges(ctx, a.ID); err != nil {
			return err
		}
		return audit.Record(ctx, s.DB.SQL(ctx), audit.Actor{Kind: "user", ID: a.ID}, "identity.resetPassword", a.ID, a.Revision+1)
	})
}
