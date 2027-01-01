package api

import (
	"time"

	"github.com/google/uuid"
)

type Selection struct {
	BoardID string `json:"boardId,omitempty"`
	View    string `json:"view,omitempty"`
	Cursor  string `json:"cursor,omitempty"`
}

type Item struct {
	Version
	BoardID   uuid.UUID `json:"boardId"`
	Target    Target    `json:"target"`
	State     State     `json:"state"`
	Count     int64     `json:"count"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
type Page struct {
	Items      []Item `json:"items"`
	NextCursor string `json:"nextCursor,omitempty"`
}

type Reason struct {
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
}

type Detail struct {
	ContentKind     string   `json:"contentKind,omitempty"`
	Case            Item     `json:"case"`
	Title           string   `json:"title"`
	Body            string   `json:"body"`
	CurrentRevision int64    `json:"currentRevision"`
	Reports         []Reason `json:"reports"`
	History         []Step   `json:"history"`
	Actions         []string `json:"actions"`
}
type Personal struct {
	Item
	Reason string `json:"reason"`
}
type PersonalPage struct {
	Items      []Personal `json:"items"`
	NextCursor string     `json:"nextCursor,omitempty"`
}
