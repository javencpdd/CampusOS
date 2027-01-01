package usecase

import (
	"context"
	"crypto/sha256"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/domain"
)

type registrationChallenges interface {
	CreateRegistrationChallenge(context.Context, domain.RegistrationChallenge) (time.Time, error)
}

func (s Registration) RequestCode(ctx context.Context, in api.RequestRegistrationCode) error {
	policy, err := s.available(ctx, true)
	if err != nil {
		return err
	}
	address, err := domain.Mailbox(in.Address)
	if err != nil {
		return err
	}
	code, digest := domain.NewToken()
	proof := domain.RegistrationChallenge{ID: uuid.New(), Token: digest, Address: sha256.Sum256([]byte(address))}
	return s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.recheck(ctx, policy); err != nil {
			return err
		}
		expires, err := s.Store.CreateRegistrationChallenge(ctx, proof)
		if err != nil {
			return err
		}
		return s.Mail.EnqueueMail(ctx, api.Mail{
			ID: proof.ID, Purpose: api.MailRegistration, Address: address, Code: code, ExpiresAt: expires,
		})
	})
}
