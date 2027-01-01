// Package api describes moderation records and commands, never storage handles.
package api

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalid  = errors.New("invalid moderation input")
	ErrHidden   = errors.New("case unavailable")
	ErrConflict = errors.New("case or subject changed")
)

type State string

const (
	Pending   State = "pending"
	Escalated State = "escalated"
	Dismissed State = "dismissed"
	Withdrawn State = "withdrawn"
	Appealed  State = "appealed"
	Restored  State = "restored"
	Upheld    State = "upheld"
)

type Version struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}
type Target struct {
	Kind     string    `json:"targetKind"`
	ID       uuid.UUID `json:"targetId"`
	Revision int64     `json:"targetRevision"`
}
type Subject struct {
	Target
	BoardID  uuid.UUID
	AuthorID uuid.UUID
}
type Record struct {
	Version
	Subject         Subject
	State           State
	Reporter        bool
	WithdrawnBy     uuid.UUID
	AppliedRevision int64
}

type Report struct {
	CommandID uuid.UUID `json:"commandId"`
	Target
	Reason string `json:"reason"`
}

type Decision struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	TargetRevision   int64     `json:"targetRevision"`
	Action           string    `json:"action"`
	Reason           string    `json:"reason"`
}

type Appeal struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Reason           string    `json:"reason"`
}

type Transition struct {
	State                  State
	ExpectedTargetRevision int64
	ChangeVisibility       bool
}
type Step struct {
	ActorKind      string    `json:"actorKind"`
	Action         string    `json:"action"`
	Reason         string    `json:"reason"`
	Revision       int64     `json:"revision"`
	TargetRevision int64     `json:"targetRevision"`
	CreatedAt      time.Time `json:"createdAt"`
}
