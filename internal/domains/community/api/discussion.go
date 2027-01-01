package api

import (
	"time"

	"github.com/google/uuid"
)

type ReplyInput struct {
	CommandID      uuid.UUID `json:"commandId"`
	ThreadRevision int64     `json:"threadRevision"`
	Body           string    `json:"body"`
}

type LikeInput struct {
	CommandID        uuid.UUID `json:"commandId"`
	TargetKind       string    `json:"targetKind"`
	TargetID         uuid.UUID `json:"targetId"`
	TargetRevision   int64     `json:"targetRevision"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Active           bool      `json:"active"`
}

type Reaction struct {
	Count    int64 `json:"count"`
	Active   bool  `json:"active"`
	Revision int64 `json:"revision"`
}

type Reply struct {
	Reference
	DisplayName string    `json:"displayName"`
	Mine        bool      `json:"mine"`
	Body        string    `json:"body"`
	CreatedAt   time.Time `json:"createdAt"`
	Like        Reaction  `json:"like"`
}

type DiscussionQuery struct {
	Cursor  string `json:"cursor,omitempty"`
	ReplyID string `json:"replyId,omitempty"`
}

type Discussion struct {
	ThreadRevision int64    `json:"threadRevision"`
	AuthorName     string   `json:"authorName"`
	Like           Reaction `json:"like"`
	Items          []Reply  `json:"items"`
	NextCursor     string   `json:"nextCursor,omitempty"`
}
