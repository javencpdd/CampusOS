package api

import (
	"github.com/google/uuid"
	"time"
)

// The personal write contract requires explicit tags and visibility.
// Existing Web publishers may omit the tags field.
type PersonalPost struct {
	CommandID  uuid.UUID  `json:"commandId"`
	BoardID    uuid.UUID  `json:"boardId"`
	Title      string     `json:"title"`
	Body       string     `json:"body"`
	Tags       []string   `json:"tags"`
	Visibility Visibility `json:"visibility"`
}

type PageQuery struct {
	Cursor string `json:"cursor,omitempty"`
	Limit  string `json:"limit,omitempty"`
}
type PersonalFilter struct {
	PageQuery
	BoardID string `json:"boardId,omitempty"`
	Tag     string `json:"tag,omitempty"`
}
type CampusFilter struct {
	PersonalFilter
	Query string `json:"q,omitempty"`
}
type TagFilter struct {
	PageQuery
	BoardID string `json:"boardId,omitempty"`
}
type TagChoice struct{ Norm, Display string }
type TagPage struct {
	Items      []string `json:"items"`
	NextCursor string   `json:"nextCursor,omitempty"`
}
type BoardPage struct {
	Items      []Board `json:"items"`
	NextCursor string  `json:"nextCursor,omitempty"`
}

type PostItem struct {
	Reference
	Kind       string     `json:"kind"`
	Board      Board      `json:"board"`
	Title      string     `json:"title"`
	Excerpt    string     `json:"excerpt"`
	Visibility Visibility `json:"visibility"`
	Tags       []string   `json:"tags"`
	Link       string     `json:"link"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
	Archived   bool       `json:"archived"`
}
type PostDetail struct {
	PostItem
	Body string `json:"body"`
}
type PostPage struct {
	Items      []PostItem `json:"items"`
	NextCursor string     `json:"nextCursor,omitempty"`
}

// Internal to the forum and the knowledge resolver. The selection is valid
// only for its originating request. Source revisions never come from a caller.
type PostSelection struct {
	Boards     []uuid.UUID
	Tag, Scope string
	Limit      int
	Mine       bool
}
type LivePost struct {
	PostDetail
	BoardRevision int64
}
