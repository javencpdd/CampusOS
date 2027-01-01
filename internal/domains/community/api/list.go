package api

import "time"

type BoardList struct {
	Items []Board `json:"items"`
}

type ThreadQuery struct {
	Kind    string `json:"kind,omitempty"`
	BoardID string `json:"boardId,omitempty"`
	Scope   string `json:"scope,omitempty"`
	Tag     string `json:"tag,omitempty"`
	Cursor  string `json:"cursor,omitempty"`
}

type ThreadSummary struct {
	FeedLabel string `json:"feedLabel,omitempty"`
	Archived  bool   `json:"archived,omitempty"`
	Reference
	Kind       string     `json:"kind"`
	Board      Board      `json:"board"`
	Title      string     `json:"title"`
	Excerpt    string     `json:"excerpt"`
	Visibility Visibility `json:"visibility"`
	Mine       bool       `json:"mine"`
	Tags       []string   `json:"tags,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
}

type ThreadPage struct {
	Items      []ThreadSummary `json:"items"`
	NextCursor string          `json:"nextCursor,omitempty"`
}
