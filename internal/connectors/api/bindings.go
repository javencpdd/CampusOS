// Package api defines the public contract for managed external connections.
package api

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

var (
	ErrInvalid  = errors.New("invalid connector request")
	ErrConflict = errors.New("connection or request changed")
)

type Accounts interface {
	MailActive(context.Context, uuid.UUID, string) (bool, error)
	RequireOwner(context.Context, identity.Actor) error
}

type Machines interface{ Machines() []identity.Machine }
type Library interface {
	PublicCollections(context.Context) ([]knowledge.Collection, error)
	PublicScope(context.Context, knowledge.Reference) error
	FindPublic(context.Context, knowledge.Reference, string) ([]knowledge.Citation, error)
	OpenPublic(context.Context, knowledge.Reference, []knowledge.Citation) ([]knowledge.Reading, error)
	Publication(context.Context, knowledge.Reference) (knowledge.Reference, error)
}

type Reference struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}

type Change struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
}

type Access struct {
	MachineID     uuid.UUID           `json:"machineId"`
	MachineDigest string              `json:"machineDigest"`
	Protocol      string              `json:"protocol"`
	Collection    knowledge.Reference `json:"collection"`
	Channel       string              `json:"channel"`
	AllowRead     bool                `json:"allowRead"`
}

type SetBinding struct {
	Change
	Access
}

type Binding struct {
	Reference
	Access
	Enabled   bool      `json:"enabled"`
	ChangedAt time.Time `json:"changedAt"`
}

type Managed struct {
	Binding
	Current bool `json:"current"`
}

type Directory struct {
	Machines    []identity.Machine     `json:"machines"`
	Collections []knowledge.Collection `json:"collections"`
	Bindings    []Managed              `json:"bindings"`
}

type Records struct {
	Cursor string `json:"cursor,omitempty"`
}

type Record struct {
	ID            uuid.UUID `json:"id"`
	Binding       Reference `json:"binding"`
	RequestID     uuid.UUID `json:"requestId"`
	Operation     string    `json:"operation"`
	Count         int       `json:"count"`
	CorrelationID uuid.UUID `json:"correlationId"`
	RecordedAt    time.Time `json:"recordedAt"`
}

type Page struct {
	Items      []Record `json:"items"`
	NextCursor string   `json:"nextCursor,omitempty"`
}
