package api

import (
	"context"
	"errors"

	"github.com/google/uuid"

	documents "github.com/campusos/CampusOS/internal/domains/documents/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

type Documents interface {
	IndexText(context.Context, identity.Actor, documents.Reference, bool) (documents.IndexText, error)
}

var (
	ErrText     = errors.New("text indexing not available")
	ErrCapacity = errors.New("document search selection limit reached")
)

type ChooseDocument struct {
	Change
	DocumentRevision int64  `json:"documentRevision"`
	Mode             string `json:"mode"`
}

type DocumentChoice struct {
	ID               uuid.UUID `json:"id"`
	Revision         int64     `json:"revision"`
	DocumentRevision int64     `json:"documentRevision"`
	Mode             string    `json:"mode"`
}

type SelectedDocument struct {
	DocumentChoice
	Title   string `json:"title"`
	Current bool   `json:"current"`
}

type Choices struct {
	Items []SelectedDocument `json:"items"`
}
