// Package api describes self-service profiles and opt-in member views.
package api

import (
	"context"
	"errors"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

var (
	ErrInvalid  = errors.New("invalid profile")
	ErrHidden   = errors.New("profile unavailable")
	ErrConflict = errors.New("profile changed")
	ErrImage    = errors.New("unusable avatar")
)

type Accounts interface {
	identity.PersonalChecker
	ChangePersonalName(context.Context, identity.Actor, string) error
	CheckSession(context.Context, identity.Actor) error
	DisplayNames(context.Context, []uuid.UUID) (map[uuid.UUID]string, error)
}
type Catalog interface {
	RequireActive(context.Context, uuid.UUID) error
	RequireSpace(context.Context, uuid.UUID) error
}
type Library interface {
	Bind(context.Context, identity.Actor, assets.Binding, int64) (assets.Metadata, error)
	Unbind(context.Context, assets.Binding) error
	OpenBound(context.Context, assets.Binding) (assets.Opened, error)
}

// Presentation is independent of the owner's private, site-wide ThemeID.
// Empty fields inherit the selected personal-space template.
type Presentation struct {
	TemplateID string   `json:"templateId,omitempty"`
	Cover      string   `json:"cover,omitempty"`
	Card       string   `json:"card,omitempty"`
	Accent     string   `json:"accent,omitempty"`
	Note       string   `json:"note,omitempty"`
	Interests  string   `json:"interests,omitempty"`
	Order      []string `json:"order,omitempty"`
	Hidden     []string `json:"hidden,omitempty"`
}

type Save struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Bio              string    `json:"bio"`
	Members          bool      `json:"members"`
	ThemeID          string    `json:"themeId"`
	Avatar           string    `json:"avatar"`
	FileID           string    `json:"fileId,omitempty"`
	FileRevision     int64     `json:"fileRevision,omitempty"`
	// Absence preserves saved settings for clients predating these options.
	Presentation *Presentation `json:"presentation,omitempty"`
}
type Reference struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}
type Profile struct {
	Reference
	DisplayName  string       `json:"displayName"`
	Bio          string       `json:"bio"`
	HasAvatar    bool         `json:"hasAvatar"`
	Presentation Presentation `json:"presentation"`
}
type Settings struct {
	Profile
	Members bool   `json:"members"`
	ThemeID string `json:"themeId"`
}
type Preference struct {
	ThemeID string `json:"themeId"`
}
type Check struct {
	Revision string `json:"revision"`
}
