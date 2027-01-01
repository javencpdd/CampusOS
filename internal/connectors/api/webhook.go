package api

import (
	"time"

	"github.com/google/uuid"

	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

type Endpoint struct {
	ID          uuid.UUID `json:"id"`
	Label       string    `json:"label"`
	Destination string    `json:"destination"`
	Digest      string    `json:"digest"`
	Idempotent  bool      `json:"idempotent"`
}

type SubscriptionScope struct {
	EndpointID     uuid.UUID           `json:"endpointId"`
	EndpointDigest string              `json:"endpointDigest"`
	Collection     knowledge.Reference `json:"collection"`
}

type Subscribe struct {
	Change
	SubscriptionScope
}

type Subscription struct {
	Reference
	SubscriptionScope
	Idempotent bool      `json:"idempotent"`
	Enabled    bool      `json:"enabled"`
	ChangedAt  time.Time `json:"changedAt"`
}

type ManagedSubscription struct {
	Subscription
	Current bool `json:"current"`
}

type Webhooks struct {
	Endpoints     []Endpoint             `json:"endpoints"`
	Collections   []knowledge.Collection `json:"collections"`
	Subscriptions []ManagedSubscription  `json:"subscriptions"`
}

// Publication is the complete, fixed outbound wire format. Its references
// convey no credentials, authority, content, publisher or membership data.
type Publication struct {
	Version    int                 `json:"version"`
	Name       string              `json:"name"`
	DeliveryID uuid.UUID           `json:"deliveryId"`
	EventID    uuid.UUID           `json:"eventId"`
	OccurredAt time.Time           `json:"occurredAt"`
	Collection knowledge.Reference `json:"collection"`
	Material   knowledge.Reference `json:"material"`
}

type Attempt struct {
	Generation int       `json:"generation"`
	StartedAt  time.Time `json:"startedAt"`
	Result     string    `json:"result"`
	HTTPStatus int       `json:"httpStatus"`
}

type Delivery struct {
	Reference
	Subscription   Reference           `json:"subscription"`
	EndpointID     uuid.UUID           `json:"endpointId"`
	EndpointDigest string              `json:"endpointDigest"`
	Idempotent     bool                `json:"idempotent"`
	EventID        uuid.UUID           `json:"eventId"`
	Collection     knowledge.Reference `json:"collection"`
	Material       knowledge.Reference `json:"material"`
	State          string              `json:"state"`
	Reason         string              `json:"reason"`
	Resolution     string              `json:"resolution"`
	CreatedAt      time.Time           `json:"createdAt"`
	AvailableAt    time.Time           `json:"availableAt"`
	History        []Attempt           `json:"history"`
}

type DeliveryQuery struct {
	Cursor string `json:"cursor,omitempty"`
	View   string `json:"view,omitempty"`
}

type Deliveries struct {
	Items      []Delivery `json:"items"`
	NextCursor string     `json:"nextCursor,omitempty"`
}

type Review struct {
	Change
	Resolution string `json:"resolution"`
}
