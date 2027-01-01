package api

import "github.com/google/uuid"

// Activity is read only for a currently visible, member-facing post. Its
// content revision is independent of the business revision used in Change.
type Activity struct {
	AuthorID uuid.UUID `json:"-"`
	Reference
	Mine     bool
	Archived bool
}

type ActivityChange struct {
	CommandID        uuid.UUID `json:"commandId"`
	ThreadRevision   int64     `json:"threadRevision"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Action           string    `json:"action"`
}

// FeedUpdate is a short display hint. Only the owning domain determines
// the next state and allowed actions. No participant names enter the feed.
type FeedUpdate struct {
	Revision int64
	Label    string
	Archived bool
}
