package api

import (
	"time"
)

type MailRecord struct {
	Reference
	State      string    `json:"state"`
	Attempts   int       `json:"attempts"`
	CreatedAt  time.Time `json:"createdAt"`
	Resolution string    `json:"resolution"`
}

type MailQueue struct {
	Available  bool         `json:"available"`
	Items      []MailRecord `json:"items"`
	NextCursor string       `json:"nextCursor,omitempty"`
}
