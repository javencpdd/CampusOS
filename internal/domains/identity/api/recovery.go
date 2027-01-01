package api

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrLimited = errors.New("verification rate limit reached")

const MailRegistration = "registration"

// Mailer receives a single short-lived delivery in the transaction that
// creates the challenge. Never put a code into an event or audit record.
type Mailer interface {
	MailEnabled() bool
	MailReady(context.Context) bool
	EnqueueMail(context.Context, Mail) error
}

type Mail struct {
	ID        uuid.UUID `json:"id"`
	Purpose   string    `json:"purpose"`
	Address   string    `json:"address"`
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type RecoveryStatus struct {
	Available     bool   `json:"available"`
	MaskedAddress string `json:"maskedAddress"`
}

type VerifyAddress struct {
	Address  string `json:"address"`
	Password string `json:"password"`
}

type ConfirmAddress struct {
	Address string `json:"address"`
	Code    string `json:"code"`
}

type RemoveAddress struct {
	Password string `json:"password"`
}
type Recover struct {
	Login string `json:"login"`
}
type Reset struct {
	Code     string `json:"code"`
	Password string `json:"password"`
}
