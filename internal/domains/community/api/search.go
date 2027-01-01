package api

import (
	"time"

	"github.com/google/uuid"
)

// CampusText is usable only inside the campus. No author-only publication,
// withdrawn thread or attachment enters this projection.
type CampusText struct {
	Reference
	BoardID                uuid.UUID
	BoardRevision          int64
	BoardName, Title, Body string
	Time                   time.Time
}
