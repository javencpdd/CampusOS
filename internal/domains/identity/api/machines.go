package api

import "github.com/google/uuid"

// Machine is a provisioned service, not a human account or cookie session.
// Its catalog digest is bound into explicit connector approvals.
type Machine struct {
	ID     uuid.UUID `json:"id"`
	Label  string    `json:"label"`
	Digest string    `json:"digest"`
}
