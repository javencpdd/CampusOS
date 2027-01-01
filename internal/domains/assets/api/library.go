// Package api describes original files and their physical retention.
// Receiving an ID or a binding never authorizes a reader.
package api

import (
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
)

const (
	MaxSize         = 8 << 20
	DefaultCapacity = 64 << 20
)

var (
	ErrInvalid     = errors.New("invalid file metadata or bytes")
	ErrQuota       = errors.New("asset quota exhausted")
	ErrConflict    = errors.New("asset state changed")
	ErrNotFound    = errors.New("asset unavailable")
	ErrUnavailable = errors.New("file storage unavailable")
)

type Reserve struct {
	CommandID uuid.UUID `json:"commandId"`
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	SHA256    string    `json:"sha256,omitempty"`
}

type Trash struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Trashed          bool      `json:"trashed"`
}

type Version struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}
type Metadata struct {
	Version
	Name      string `json:"name"`
	MediaType string `json:"mediaType"`
	Size      int64  `json:"size"`
}
type Entry struct {
	Metadata
	CreatedAt  time.Time `json:"createdAt"`
	References int64     `json:"references"`
}
type Query struct {
	View   string `json:"view,omitempty"`
	Cursor string `json:"cursor,omitempty"`
}
type Usage struct {
	Capacity int64 `json:"capacity"`
	Reserved int64 `json:"reserved"`
	Used     int64 `json:"used"`
}
type Page struct {
	Enabled    bool    `json:"enabled"`
	Usage      Usage   `json:"usage"`
	Items      []Entry `json:"items"`
	NextCursor string  `json:"nextCursor,omitempty"`
}

// Opened transfers stream ownership to the caller. Digest and path are not
// part of the HTTP metadata.
type Opened struct {
	Metadata
	File io.ReadCloser
}

// Binding links one source-owned reference with one immutable object.
type Binding struct {
	ID       uuid.UUID
	Source   string
	ObjectID uuid.UUID
}
