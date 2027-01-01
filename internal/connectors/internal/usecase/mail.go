package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/platform/outbound"
)

type Relay interface {
	Ready(context.Context) bool
	Digest() string
	Seal(identity.Mail) ([]byte, error)
	Open(uuid.UUID, []byte) (identity.Mail, error)
	Send(context.Context, identity.Mail) (int, error)
}

type MailStore interface {
	EnqueueMail(context.Context, domain.Letter, time.Time) error
	NextMail(context.Context) (domain.Letter, error)
	StartMail(context.Context, domain.Letter) error
	EndMail(context.Context, domain.Letter, string, time.Duration, bool) error
}

func (s Service) MailEnabled() bool { return s.Relay.Digest() != "" }
func (s Service) EnqueueMail(ctx context.Context, msg identity.Mail) error {
	if !s.DB.InTransaction(ctx) || !s.MailEnabled() {
		return api.ErrInvalid
	}
	sealed, err := s.Relay.Seal(msg)
	if err != nil {
		return err
	}
	return s.Store.EnqueueMail(ctx, domain.Letter{ID: msg.ID, Digest: s.Relay.Digest(), Sealed: sealed}, msg.ExpiresAt)
}

func (s Service) DispatchMail(ctx context.Context) error {
	if s.DB.InTransaction(ctx) {
		return api.ErrInvalid
	}
	var job domain.Letter
	var letter identity.Mail
	send := false
	err := s.DB.Within(ctx, func(tx context.Context) error {
		var err error
		job, err = s.Store.NextMail(tx)
		if err != nil {
			return err
		}
		discard := func() error { return s.Store.EndMail(tx, job, domain.FinalMail(job.Attempts), 0, false) }
		if job.Expired || job.Attempts >= 3 || job.Digest != s.Relay.Digest() {
			return discard()
		}
		letter, err = s.Relay.Open(job.ID, job.Sealed)
		if err != nil {
			return discard()
		}
		ok, err := s.Accounts.MailActive(tx, job.ID, letter.Purpose)
		if err != nil {
			return err
		}
		if !ok {
			return discard()
		}
		if err = s.Store.StartMail(tx, job); err != nil {
			return err
		}
		job.Attempts++
		send = true
		return nil
	})
	if err != nil || !send {
		return err
	}
	state, delay := s.deliverMail(ctx, letter, job.Attempts)
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	return s.Store.EndMail(finish, job, state, delay, true)
}

func (s Service) deliverMail(parent context.Context, letter identity.Mail, attempt int) (string, time.Duration) {
	ctx, cancel := context.WithTimeout(parent, 6*time.Second)
	defer cancel()
	ctx, stop := outbound.Watch(ctx, events.ErrStale, func(probe context.Context) error {
		return s.DB.Within(probe, func(tx context.Context) error {
			ok, err := s.Accounts.MailActive(tx, letter.ID, letter.Purpose)
			if err != nil {
				return err
			}
			if !ok {
				return events.ErrStale
			}
			return nil
		})
	})
	status, err := s.Relay.Send(ctx, letter)
	stop()
	if err == nil && status >= 200 && status < 300 {
		return "accepted", 0
	}
	if errors.Is(context.Cause(ctx), events.ErrStale) || parent.Err() != nil {
		return "unknown", 0
	}
	if delay := domain.RetryDelay(true, attempt, status); delay != 0 {
		return "queued", delay
	}
	return "unknown", 0
}
