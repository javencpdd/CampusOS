package api

import "time"

// Thread is a reader-specific projection. It carries no login, password,
// credential, unfiltered user record or raw database row.
type Thread struct {
	Archived bool `json:"archived,omitempty"`
	Reference
	Kind       string     `json:"kind"`
	Board      Board      `json:"board"`
	Title      string     `json:"title"`
	Body       string     `json:"body"`
	Visibility Visibility `json:"visibility"`
	Mine       bool       `json:"mine"`
	Tags       []string   `json:"tags,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}
