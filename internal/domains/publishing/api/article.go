// Package api contains the structured publishing contract. No HTML,
// object paths or raw storage credentials are part of a document.
package api

import (
	"errors"

	"github.com/google/uuid"
)

var (
	ErrInvalid  = errors.New("invalid article")
	ErrConflict = errors.New("article changed")
	ErrHidden   = errors.New("article unavailable")
)

type Span struct {
	Text   string `json:"text"`
	Bold   bool   `json:"bold,omitempty"`
	Italic bool   `json:"italic,omitempty"`
	Code   bool   `json:"code,omitempty"`
	Link   string `json:"link,omitempty"`
}
type Block struct {
	Kind  string `json:"kind"`
	Spans []Span `json:"spans"`
}

// New references use an owned file ID plus library revision. Existing
// references can be retained without reopening the owner's private library.
type Selection struct {
	ObjectID       string `json:"objectId,omitempty"`
	ObjectRevision int64  `json:"objectRevision,omitempty"`
	KeepID         string `json:"keepId,omitempty"`
	Caption        string `json:"caption,omitempty"`
	Inline         bool   `json:"inline,omitempty"`
}
type Manuscript struct {
	Title  string      `json:"title"`
	Blocks []Block     `json:"blocks"`
	Files  []Selection `json:"files"`
}
type Create struct {
	CommandID  uuid.UUID `json:"commandId"`
	BoardID    uuid.UUID `json:"boardId"`
	Visibility string    `json:"visibility"`
	Manuscript
}
type Revise struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Manuscript
}
type Version struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}
type Check struct {
	Revision string `json:"revision"`
}
type Attachment struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	MediaType string    `json:"mediaType"`
	Size      int64     `json:"size"`
	Inline    bool      `json:"inline"`
	Caption   string    `json:"caption"`
}
type Article struct {
	Version
	Blocks []Block      `json:"blocks"`
	Files  []Attachment `json:"files"`
}
