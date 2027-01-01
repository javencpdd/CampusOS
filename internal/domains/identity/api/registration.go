package api

import (
	"time"

	"github.com/google/uuid"
)

// The public registration command never accepts a role or account kind.
type SignUp struct {
	Login       string `json:"login"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
}

type RegistrationRequest struct {
	Login       string `json:"login"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
	Address     string `json:"address,omitempty"`
	Code        string `json:"code,omitempty"`
}

type RequestRegistrationCode struct {
	Address string `json:"address"`
}

type Registration struct {
	Recovery      bool `json:"recovery"`
	Open          bool `json:"open"`
	EmailRequired bool `json:"emailRequired"`
}

// RegistrationSettings exposes only the effective policy and a coarse
// delivery state. Credentials and the relay URL stay on the server.
type RegistrationSettings struct {
	Mode       string    `json:"mode"`
	Locked     bool      `json:"locked"`
	Revision   int64     `json:"revision"`
	ChangedAt  time.Time `json:"changedAt"`
	Open       bool      `json:"open"`
	MailStatus string    `json:"mailStatus"`
}

type RegistrationUpdate struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Mode             string    `json:"mode"`
}
