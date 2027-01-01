package api

import "github.com/google/uuid"

// Evidence is an in-process projection. Only authorized review reads may
// receive it. The API for a complaint does not include any body text.
type Evidence struct {
	Reference
	Kind        string
	ContentKind string
	BoardID     uuid.UUID
	AuthorID    uuid.UUID
	Published   bool
	Title       string
	Body        string
}
