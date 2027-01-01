// Package api describes a private document. Access revisions and immutable
// file version numbers serve different purposes and never go backwards.
package api

import (
	"errors"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
)

var (
	ErrInvalid   = errors.New("invalid document")
	ErrHidden    = errors.New("document unavailable")
	ErrConflict  = errors.New("document changed")
	ErrDuplicate = errors.New("original is already in this document")
)

type Reference struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}
type Create struct {
	CommandID uuid.UUID      `json:"commandId"`
	Title     string         `json:"title"`
	File      assets.Version `json:"file"`
}
type Change struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
}
type Rename struct {
	Change
	Title string `json:"title"`
}
type Replace struct {
	Change
	File assets.Version `json:"file"`
}
type Select struct {
	Change
	Version int64 `json:"version"`
}
type Trash struct {
	Change
	Trashed bool `json:"trashed"`
}
