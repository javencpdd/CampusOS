// Package api contains data-only site presentation contracts.
package api

import (
	"context"
	"errors"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

var (
	ErrInvalid  = errors.New("invalid presentation")
	ErrHidden   = errors.New("no such theme")
	ErrConflict = errors.New("presentation changed")
)

type Accounts interface {
	RequireOwner(context.Context, identity.Actor) error
	CheckSession(context.Context, identity.Actor) error
}
type Reference struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}
type Palette struct {
	Name    string `json:"name"`
	Accent  string `json:"accent"`
	Corners string `json:"corners"`
	Enabled bool   `json:"enabled"`
}
type Theme struct {
	PackInfo
	Reference
	Palette
}
type Catalog struct {
	AdminThemeID string  `json:"adminThemeId,omitempty"`
	SpaceThemeID string  `json:"spaceThemeId,omitempty"`
	Brand        string  `json:"brand"`
	ThemeID      string  `json:"themeId"`
	Revision     int64   `json:"revision"`
	Themes       []Theme `json:"themes"`
}
type Publish struct {
	CommandID        uuid.UUID `json:"commandId"`
	ThemeID          string    `json:"themeId,omitempty"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Palette
}
type Settings struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Brand            string    `json:"brand"`
	ThemeID          string    `json:"themeId"`
}
