// Package api exposes recipient-scoped inbox values. No author contact data
// or message bodies are copied into these responses.
package api

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalid  = errors.New("invalid notification request")
	ErrConflict = errors.New("notification preferences changed")
	ErrNotFound = errors.New("notification unavailable")
)

type Query struct {
	View   string `json:"view,omitempty"`
	Cursor string `json:"cursor,omitempty"`
}

type Item struct {
	ID         uuid.UUID `json:"id"`
	Kind       string    `json:"kind"`
	Read       bool      `json:"read"`
	OccurredAt time.Time `json:"occurredAt"`
	Title      string    `json:"title,omitempty"`
	ThreadID   string    `json:"threadId,omitempty"`
	ReplyID    string    `json:"replyId,omitempty"`
	State      string    `json:"state,omitempty"`
}

type Page struct {
	Items      []Item `json:"items"`
	NextCursor string `json:"nextCursor,omitempty"`
}

type Preferences struct {
	Aid      bool  `json:"aid"`
	Replies  bool  `json:"replies"`
	Likes    bool  `json:"likes"`
	Revision int64 `json:"revision"`
}

type Update struct {
	Aid              bool      `json:"aid"`
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Replies          bool      `json:"replies"`
	Likes            bool      `json:"likes"`
}
