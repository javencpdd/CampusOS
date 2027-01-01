package api

import (
	"time"

	"github.com/google/uuid"
)

// Citation identifies a specific source edition and a specific access
// policy. A caller must still establish current access to the original.
type Citation struct {
	Kind          string    `json:"kind"`
	ID            uuid.UUID `json:"id"`
	Revision      int64     `json:"revision"`
	ScopeRevision int64     `json:"scopeRevision"`
}

type Search struct {
	Query  string `json:"query"`
	Area   string `json:"area"`
	Cursor string `json:"cursor,omitempty"`
}

type Hit struct {
	PassageStart int       `json:"passageStart"`
	Source       Citation  `json:"source"`
	Title        string    `json:"title"`
	Origin       string    `json:"origin"`
	Summary      string    `json:"summary"`
	Time         time.Time `json:"time"`
}

type Results struct {
	Items      []Hit  `json:"items"`
	NextCursor string `json:"nextCursor,omitempty"`
}

type Reading struct {
	Source Citation  `json:"source"`
	Title  string    `json:"title"`
	Origin string    `json:"origin"`
	Body   string    `json:"body"`
	Time   time.Time `json:"time"`
}
