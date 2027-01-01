package api

import "github.com/google/uuid"

type NoticeKey struct {
	Kind       string
	ResourceID uuid.UUID
	Revision   int64
}

// Notice is reconstructed for an exact event version, both when work is
// delivered and again for each inbox read. Never copy this into the inbox.
type Notice struct {
	RecipientID uuid.UUID
	ThreadID    uuid.UUID
	ReplyID     uuid.UUID
	Title       string
}
