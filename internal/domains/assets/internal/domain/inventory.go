package domain

import "github.com/google/uuid"

// Stored names are validated before reaching the use case. Unknown files
// and invalid entries have no ID and must never be auto-adopted or removed.
type Stored struct {
	ID     uuid.UUID
	Staged bool
}

func (s Stored) Expected(state string) bool {
	switch state {
	case Ready, Trash:
		return !s.Staged
	case Writing, Cancelled, Purging:
		return true
	}
	return false
}
