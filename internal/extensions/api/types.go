// Package api exposes only management and review projections.
package api

import (
	"context"
	"errors"
	"time"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
	"github.com/google/uuid"
)

var (
	ErrInvalid   = errors.New("invalid management package request")
	ErrConflict  = errors.New("management package changed")
	ErrHidden    = errors.New("management package unavailable")
	ErrLimit     = errors.New("management directory full")
	ErrSignature = errors.New("management signature invalid")
	ErrCandidate = errors.New("incompatible management package")
	ErrOccupied  = errors.New("capability already active in this board")
)

type Accounts interface {
	RequireOwner(context.Context, identity.Actor) error
	RequireReviewer(context.Context, identity.Actor, uuid.UUID) error
}

type Reference struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}

type Add struct {
	CommandID uuid.UUID `json:"commandId"`
	Bundle    string    `json:"bundle"`
}
type Candidate struct {
	PackageID uuid.UUID `json:"packageId"`
	Digest    string    `json:"digest"`
}
type Create struct {
	CommandID uuid.UUID `json:"commandId"`
	Label     string    `json:"label"`
	Candidate
}
type Action struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
}
type Approval struct {
	Action
	Digest string      `json:"digest"`
	Boards []uuid.UUID `json:"boards"`
}
type Change struct {
	Action
	Candidate
}

type Directory struct {
	Publishers    []string       `json:"publishers"`
	InvalidTrust  bool           `json:"invalidTrust"`
	Packages      []Package      `json:"packages"`
	Installations []Installation `json:"installations"`
}
type Package struct {
	Reference
	Publisher  string     `json:"publisher"`
	Plugin     string     `json:"plugin"`
	Version    string     `json:"version"`
	Digest     string     `json:"digest"`
	Capability string     `json:"capability"`
	HostAPI    int        `json:"hostApi"`
	Rules      []sdk.Rule `json:"rules"`
	Trusted    bool       `json:"trusted"`
	CreatedAt  time.Time  `json:"createdAt"`
}
type Installation struct {
	Reference
	PackageID  uuid.UUID   `json:"packageId"`
	Label      string      `json:"label"`
	Status     string      `json:"status"`
	GrantEpoch int64       `json:"grantEpoch"`
	Boards     []uuid.UUID `json:"boards"`
	Previous   []uuid.UUID `json:"previous"`
	Quarantine string      `json:"quarantine,omitempty"`
	LastResult string      `json:"lastResult,omitempty"`
	LastRun    string      `json:"lastRun,omitempty"`
}
