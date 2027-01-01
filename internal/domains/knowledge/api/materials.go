// Package api defines the school library's public and management contracts.
// A public edition never carries membership data or an unpublished draft.
package api

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

var (
	ErrInvalid  = errors.New("invalid library request")
	ErrConflict = errors.New("library changed")
	ErrHidden   = errors.New("source unavailable")
	ErrMember   = errors.New("collection member not available")
	ErrFull     = errors.New("collection limit reached")
)

type Accounts interface {
	CheckSession(context.Context, identity.Actor) error
	RequireOwner(context.Context, identity.Actor) error
	DisplayNames(context.Context, []uuid.UUID) (map[uuid.UUID]string, error)
}

type Reference struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}

type Change struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
}

type CollectionInfo struct {
	Name     string `json:"name"`
	Audience string `json:"audience"`
	Enabled  bool   `json:"enabled"`
}

type SetCollection struct {
	Change
	CollectionInfo
	Members []uuid.UUID `json:"members"`
}

type Collection struct {
	Reference
	CollectionInfo
}

type Member struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type Managed struct {
	Collection
	Members []Member `json:"members"`
}

type Management struct {
	Collections []Managed `json:"collections"`
}

type Directory struct {
	Collections []Collection `json:"collections"`
}

type Content struct {
	Title  string `json:"title"`
	Origin string `json:"origin"`
	Body   string `json:"body"`
}

type Write struct {
	Change
	Collection Reference `json:"collection"`
	Action     string    `json:"action"`
	Content
}

type Withdraw struct {
	Change
	Collection Reference `json:"collection"`
}

type PageQuery struct {
	Cursor string `json:"cursor,omitempty"`
}

type Overview struct {
	Reference
	Title  string    `json:"title"`
	Origin string    `json:"origin"`
	Time   time.Time `json:"time"`
}

type Page struct {
	Items      []Overview `json:"items"`
	NextCursor string     `json:"nextCursor,omitempty"`
}

type Record struct {
	Overview
	Action            string `json:"action"`
	PublishedRevision int64  `json:"publishedRevision"`
}

type Records struct {
	Items      []Record `json:"items"`
	NextCursor string   `json:"nextCursor,omitempty"`
}

type RevisionQuery struct {
	Revision string `json:"revision"`
}

type Revision struct {
	Record
	Body       string    `json:"body"`
	Collection Reference `json:"collection"`
}

type HistoryQuery struct {
	Before string `json:"before,omitempty"`
}

type History struct {
	Items      []Record `json:"items"`
	NextBefore string   `json:"nextBefore,omitempty"`
}

type Edition struct {
	Overview
	Body       string     `json:"body"`
	Collection Collection `json:"collection"`
}
