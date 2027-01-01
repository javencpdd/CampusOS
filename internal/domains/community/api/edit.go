package api

import "github.com/google/uuid"

type EditPost struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Title            *string   `json:"title,omitempty"`
	Body             *string   `json:"body,omitempty"`
	Tags             *[]string `json:"tags,omitempty"`
}
