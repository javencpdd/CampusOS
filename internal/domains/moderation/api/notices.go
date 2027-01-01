package api

import "github.com/google/uuid"

// These projections carry no free text, complainant identity in the
// author's copy, or original title/body.
type Recipients struct {
	Author    uuid.UUID
	Reporters []uuid.UUID
}
type Outcome struct {
	Revision int64
	State    State
	Author   bool
}
