// Package api defines the approved model, its limits and bounded execution.
package api

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

const Scene = "admin.manual-draft"

type Accounts interface {
	RequireOwner(context.Context, identity.Actor) error
}

var (
	ErrInvalid     = errors.New("invalid model request")
	ErrConflict    = errors.New("model settings or run changed")
	ErrUnavailable = errors.New("model unavailable")
	ErrBudget      = errors.New("daily model allowance reached")
	ErrBusy        = errors.New("model concurrency limit reached")
	ErrStopped     = errors.New("model run stopped")
	ErrUnknown     = errors.New("model result unknown")
	ErrProvider    = errors.New("provider could not supply an answer")
)

type Reference struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}

type Target struct {
	ID            string `json:"modelId"`
	ProviderID    string `json:"providerId"`
	Protocol      string `json:"protocol"`
	MaxTokens     int    `json:"maxOutputTokens"`
	Capability    string `json:"capability"`
	Ready         bool   `json:"ready"`
	Label         string `json:"label"`
	Model         string `json:"model"`
	Origin        string `json:"origin"`
	Digest        string `json:"digest"`
	Provider      string `json:"provider"`
	Authenticated bool   `json:"authenticated"`
}

type Limits struct {
	DailyLimit      int `json:"dailyLimit"`
	PerAdmin        int `json:"perAdmin"`
	ConcurrentLimit int `json:"concurrentLimit"`
	TimeoutSeconds  int `json:"timeoutSeconds"`
	OutputTokens    int `json:"outputTokens"`
}

type Settings struct {
	Enabled      bool   `json:"enabled"`
	TargetID     string `json:"modelId"`
	ProviderID   string `json:"providerId"`
	TargetDigest string `json:"targetDigest"`
	Limits
}

type Policy struct {
	SceneID string `json:"sceneId"`
	Reference
	Settings
	ChangedAt time.Time `json:"changedAt"`
}

type Change struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
}

type Configure struct {
	Change
	Settings
}

type Management struct {
	Policy         Policy   `json:"scene"`
	InvalidCatalog bool     `json:"invalidCatalog"`
	PersonalUsed   int      `json:"personalUsed"`
	Targets        []Target `json:"targets"`
	Available      bool     `json:"available"`
	Day            string   `json:"day"`
	Used           int      `json:"used"`
	Remaining      int      `json:"remaining"`
	Running        int      `json:"running"`
	Unresolved     int      `json:"unresolved"`
}
