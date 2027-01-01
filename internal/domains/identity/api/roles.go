package api

import "github.com/google/uuid"

type Role string

const (
	Owner     Role = "owner"
	Reviewer  Role = "reviewer"
	Moderator Role = "moderator"
)

// Scope is for navigation only. Mutations must recheck the current binding.
type Scope struct {
	Owner  bool        `json:"owner"`
	Boards []uuid.UUID `json:"boards"`
}
