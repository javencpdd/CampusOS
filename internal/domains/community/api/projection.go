package api

import "github.com/google/uuid"

const (
	Post       = "post"
	Article    = "article"
	MutualAid  = "mutualaid"
	Secondhand = "secondhand"
)

// Projection is supplied only by the corresponding application command.
// Its body is searchable plain text, never executable HTML.
type Projection struct {
	Kind       string
	BoardID    uuid.UUID
	Title      string
	Body       string
	Visibility Visibility
}

type Edit struct {
	Reference
	Kind  string
	Title string
	Body  string
}
