package api

import (
	"context"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/google/uuid"
	"time"
)

const (
	Standalone      = "file"
	NewDocument     = "new-document"
	DocumentVersion = "version"
)

type PersonalReserve struct {
	CommandID  uuid.UUID `json:"commandId"`
	Name       string    `json:"name"`
	Size       int64     `json:"size"`
	SHA256     string    `json:"sha256"`
	Purpose    string    `json:"purpose"`
	DocumentID string    `json:"documentId,omitempty"`
}

type PersonalFile struct {
	Metadata
	CreatedAt time.Time `json:"createdAt"`
}
type FilePage struct {
	Items      []PersonalFile `json:"items"`
	NextCursor string         `json:"nextCursor,omitempty"`
}

type PersonalQuery struct {
	Cursor string `json:"cursor,omitempty"`
	Limit  string `json:"limit,omitempty"`
}
type ContentQuery struct {
	Revision string `json:"revision"`
}

// The source domain checks current ownership, visibility and authorization
// on reservation and again before sealing a version upload.
type DocumentCheck func(context.Context, identity.Actor, uuid.UUID) error
