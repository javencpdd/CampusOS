// Package api separates school-wide calendar changes from personal entries.
package api

import (
	"context"
	"errors"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

var (
	ErrInvalid  = errors.New("invalid calendar or entry")
	ErrHidden   = errors.New("term or entry unavailable")
	ErrConflict = errors.New("calendar or timetable changed")
	ErrClosed   = errors.New("term is read-only")
	ErrRange    = errors.New("term range would exclude existing entries")
	ErrOverlap  = errors.New("time conflicts with another entry")
)

type Accounts interface {
	CheckSession(context.Context, identity.Actor) error
	RequireOwner(context.Context, identity.Actor) error
}
type Reference struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}
type Adjustment struct {
	Date    string `json:"date"`
	Follows string `json:"follows,omitempty"`
	Reason  string `json:"reason"`
}
type Rules struct {
	Name        string       `json:"name"`
	StartsOn    string       `json:"startsOn"`
	Weeks       int          `json:"weeks"`
	Closed      bool         `json:"closed"`
	Adjustments []Adjustment `json:"adjustments"`
}
type Manage struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Rules
}
type Term struct {
	Reference
	Rules
}
type Catalog struct {
	Today string `json:"today"`
	Terms []Term `json:"terms"`
}
