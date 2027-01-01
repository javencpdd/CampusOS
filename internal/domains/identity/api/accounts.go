// Package api contains only the values that other domains may see.
package api

import (
	"errors"

	"github.com/google/uuid"
)

type Kind string

const (
	User  Kind = "user"
	Admin Kind = "admin"
)

type Actor struct {
	Personal  *PersonalAccess `json:"-"`
	SessionID uuid.UUID       `json:"-"`
	ID        uuid.UUID       `json:"id"`
	Kind      Kind            `json:"kind"`
	Revision  int64           `json:"-"`
}

func (a Actor) Is(kind Kind) bool { return a.ID != uuid.Nil && a.Revision > 0 && a.Kind == kind }

type Account struct {
	Actor
	DisplayName string `json:"displayName"`
}

type CreateAccount struct {
	Kind        Kind
	Login       string
	DisplayName string
	Password    string
}

var (
	ErrUnavailableTarget = errors.New("assignment target is unavailable")
	ErrInvalid           = errors.New("invalid account details")
	ErrConflict          = errors.New("account already exists")
	ErrUnauthenticated   = errors.New("sign in required")
	ErrForbidden         = errors.New("access denied")
)
