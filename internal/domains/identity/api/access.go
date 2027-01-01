package api

import (
	"context"

	"github.com/google/uuid"
)

// BoardDirectory is implemented by the community owner. The read must
// participate in the same transaction as the grant.
type BoardDirectory interface {
	BoardEnabled(context.Context, uuid.UUID) (bool, error)
}

type RoleChange struct {
	CommandID        uuid.UUID `json:"commandId"`
	BoardID          uuid.UUID `json:"boardId"`
	Login            string    `json:"login"`
	Role             Role      `json:"role"`
	Active           bool      `json:"active"`
	ExpectedRevision int64     `json:"expectedRevision"`
}

type RoleVersion struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}

type Binding struct {
	RoleVersion
	BoardID     uuid.UUID `json:"boardId"`
	Login       string    `json:"login"`
	DisplayName string    `json:"displayName"`
	Role        Role      `json:"role"`
	Active      bool      `json:"active"`
}

type Bindings struct {
	Items []Binding `json:"items"`
}
