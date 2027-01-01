package api

import "time"

type File struct {
	Number    int64     `json:"number"`
	Name      string    `json:"name"`
	MediaType string    `json:"mediaType"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
}
type Summary struct {
	Reference
	Title     string    `json:"title"`
	Current   File      `json:"current"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
type Query struct {
	View   string `json:"view,omitempty"`
	Cursor string `json:"cursor,omitempty"`
}
type Page struct {
	Items      []Summary `json:"items"`
	NextCursor string    `json:"nextCursor,omitempty"`
}
type HistoryQuery struct {
	Revision string `json:"revision"`
	Before   string `json:"before,omitempty"`
}
type History struct {
	Items      []File `json:"items"`
	NextBefore string `json:"nextBefore,omitempty"`
}
type Download struct {
	Revision string `json:"revision"`
	Version  string `json:"version,omitempty"`
}
