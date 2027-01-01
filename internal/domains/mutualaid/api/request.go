// Package api defines the mutual aid contract without disclosing actor IDs.
package api

import (
	"context"
	"time"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

type Open struct {
	CommandID uuid.UUID `json:"commandId"`
	BoardID   uuid.UUID `json:"boardId"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Category  string    `json:"category"`
	Location  string    `json:"location,omitempty"`
}

type Request struct {
	ID             uuid.UUID `json:"id"`
	Revision       int64     `json:"revision"`
	ThreadRevision int64     `json:"threadRevision"`
	Category       string    `json:"category"`
	Location       string    `json:"location"`
	State          string    `json:"state"`
	ChangedAt      time.Time `json:"changedAt"`
	Participant    string    `json:"participant,omitempty"`
	Joined         bool      `json:"joined"`
	Actions        []string  `json:"actions"`
}

type Directory interface {
	DisplayNames(context.Context, []uuid.UUID) (map[uuid.UUID]string, error)
}
type Service interface {
	OpenRequest(context.Context, identity.Actor, Open) (forum.Reference, error)
	ReadRequest(context.Context, identity.Actor, uuid.UUID) (Request, error)
	ChangeRequest(context.Context, identity.Actor, uuid.UUID, forum.ActivityChange) (forum.Reference, error)
}

type Target struct {
	RecipientID    uuid.UUID
	ThreadRevision int64
	State          string
}
