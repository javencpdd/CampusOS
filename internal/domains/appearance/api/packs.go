package api

import (
	"github.com/campusos/CampusOS/sdk/theme"
	"github.com/google/uuid"
	"time"
)

// PackInfo is the lightweight catalog entry. No inline image or draft data
// is included in a directory response. An empty slug denotes a palette.
type PackInfo struct {
	Target  string `json:"target,omitempty"`
	Slug    string `json:"slug,omitempty"`
	Version string `json:"version,omitempty"`
	Latest  string `json:"latest,omitempty"`
	Author  string `json:"author,omitempty"`
	Removed bool   `json:"removed,omitempty"`
}
type Inspect struct {
	Source string `json:"source"`
}
type EditionQuery struct {
	ThemeID  string `json:"themeId"`
	Revision string `json:"revision"`
}
type HistoryQuery struct {
	ThemeID string `json:"themeId"`
	Before  string `json:"before,omitempty"`
}
type Record struct {
	Revision  int64     `json:"revision"`
	Version   string    `json:"version"`
	Action    string    `json:"action"`
	Name      string    `json:"name"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"createdAt"`
}
type History struct {
	Items []Record `json:"items"`
	Next  string   `json:"next,omitempty"`
}
type Selected struct {
	Packs []theme.Pack `json:"packs"`
}
type Edit struct {
	Pack         theme.Pack `json:"pack"`
	ThemeID      string     `json:"themeId,omitempty"`
	BaseRevision int64      `json:"baseRevision"`
}
type Install struct {
	Edit
	CommandID     uuid.UUID `json:"commandId"`
	DraftRevision int64     `json:"draftRevision,omitempty"`
}
type Change struct {
	ThemeID          string    `json:"themeId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	CommandID        uuid.UUID `json:"commandId"`
	Action           string    `json:"action"`
	Revision         int64     `json:"revision,omitempty"`
}
type Select struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Target           string    `json:"target"`
	ThemeID          string    `json:"themeId"`
}
type Draft struct {
	Revision int64  `json:"revision"`
	Entries  []Edit `json:"entries"`
}
type DraftKey struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
}
type SaveDraft struct {
	DraftKey
	Edit
}
