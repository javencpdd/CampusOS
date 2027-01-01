package api

import (
	"context"

	"github.com/google/uuid"
)

// Reference is the immutable file claim recorded by a source. Profiles
// retain only an owner and an object, without copying the file metadata.
type Reference struct {
	ID        uuid.UUID
	ObjectID  uuid.UUID
	OwnerID   uuid.UUID
	Name      string
	MediaType string
	Size      int64
}

const ReferenceLimit = 256

// A reference page is ordered by binding ID. A nil cursor starts the scan.
// These functions are wired only for the operator's integrity check.
type ReferencePage func(context.Context, *uuid.UUID) ([]Reference, error)
type Sources map[string]ReferencePage
