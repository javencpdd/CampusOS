package api

import "github.com/google/uuid"

type NewBoard struct {
	CommandID uuid.UUID `json:"commandId"`
	Name      string    `json:"name"`
}
type EditBoard struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Name             string    `json:"name"`
	Enabled          bool      `json:"enabled"`
}
type ManagedBoard struct {
	Board
	Enabled  bool  `json:"enabled"`
	Revision int64 `json:"revision"`
}
type Administration struct {
	Boards []ManagedBoard `json:"boards"`
}
