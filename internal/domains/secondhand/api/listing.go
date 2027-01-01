// Package api defines secondhand listings. Amounts are integer CNY fen.
package api

import (
	"context"
	"time"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

type Publish struct {
	CommandID uuid.UUID `json:"commandId"`
	BoardID   uuid.UUID `json:"boardId"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	PriceFen  int64     `json:"priceFen"`
	Condition string    `json:"condition"`
	Method    string    `json:"method"`
	Location  string    `json:"location,omitempty"`
}
type Listing struct {
	ID             uuid.UUID `json:"id"`
	Revision       int64     `json:"revision"`
	ThreadRevision int64     `json:"threadRevision"`
	PriceFen       int64     `json:"priceFen"`
	Condition      string    `json:"condition"`
	Method         string    `json:"method"`
	Location       string    `json:"location"`
	State          string    `json:"state"`
	ChangedAt      time.Time `json:"changedAt"`
	Actions        []string  `json:"actions"`
}

type Service interface {
	PublishListing(context.Context, identity.Actor, Publish) (forum.Reference, error)
	ReadListing(context.Context, identity.Actor, uuid.UUID) (Listing, error)
	ChangeListing(context.Context, identity.Actor, uuid.UUID, forum.ActivityChange) (forum.Reference, error)
}
