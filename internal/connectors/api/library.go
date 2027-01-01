package api

import (
	"github.com/google/uuid"

	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

type Tools struct {
	AllowRead bool `json:"allowRead"`
}

type Search struct {
	RequestID uuid.UUID `json:"requestId"`
	Query     string    `json:"query"`
}

type Open struct {
	RequestID uuid.UUID          `json:"requestId"`
	Source    knowledge.Citation `json:"source"`
}

type Message struct {
	RequestID uuid.UUID `json:"requestId"`
	Channel   string    `json:"channel"`
	Text      string    `json:"text"`
}

type Item struct {
	Source knowledge.Citation `json:"source"`
	Title  string             `json:"title"`
	Origin string             `json:"origin"`
}

type Matches struct {
	Items []Item `json:"items"`
}
