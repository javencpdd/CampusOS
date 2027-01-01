package api

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
)

// A personal capability never conveys moderator or administration authority.
const (
	CampusRead       = "posts.campus.read"
	MineRead         = "posts.mine.read"
	MineWrite        = "posts.mine.write"
	FilesList        = "files.list"
	FilesDownload    = "files.download"
	FilesWrite       = "files.write"
	ProfileRead      = "profile.read"
	ProfileWrite     = "profile.write"
	PersonalSession  = "personal.session"
	PersonalDiscover = "personal.discover"
	PersonalInspect  = "device.inspect"
	PersonalExchange = "device.exchange"
	PersonalRevoke   = "device.revoke"
	PersonalForget   = "device.forget"
)

var ErrPersonalLimit = errors.New("personal access budget reached")
var ErrPersonalMissing = errors.New("personal object not found")

type ResourceSet struct {
	All bool        `json:"all"`
	IDs []uuid.UUID `json:"ids"`
}

func (s ResourceSet) Allows(id uuid.UUID) bool {
	return id != uuid.Nil && (s.All || slices.Contains(s.IDs, id))
}

type Resources struct {
	Boards          ResourceSet `json:"boards"`
	Documents       ResourceSet `json:"documents"`
	Files           ResourceSet `json:"files"`
	CreatePosts     bool        `json:"createPosts"`
	CreateDocuments bool        `json:"createDocuments"`
	CreateFiles     bool        `json:"createFiles"`
}
type Authorization struct {
	Scopes    []string  `json:"scopes"`
	Resources Resources `json:"resources"`
}

func (a Authorization) Has(scope string) bool { return slices.Contains(a.Scopes, scope) }
func IsDeviceAction(scope string) bool {
	return scope == PersonalInspect || scope == PersonalExchange || scope == PersonalRevoke || scope == PersonalForget
}
func IsPersonalScope(scope string) bool {
	switch scope {
	case CampusRead, MineRead, MineWrite, FilesList, FilesDownload, FilesWrite, ProfileRead, ProfileWrite:
		return true
	}
	return false
}

// PersonalAccess is internal proof of which secret was verified. It never
// substitutes for a Web session. Revalidate it inside the business transaction.
type PersonalAccess struct {
	Authorization
	DeviceID, GrantID, GrantRef, TokenID uuid.UUID
	KeyRevision                          int64
	ExpiresAt                            time.Time
	Action                               string
}

type PersonalChecker interface {
	CheckPersonal(context.Context, Actor, ...string) error
}

type PersonalSessionInfo struct {
	Authorization
	Version   string    `json:"version"`
	AccountID uuid.UUID `json:"accountId"`
	SiteID    uuid.UUID `json:"siteId"`
	DeviceID  uuid.UUID `json:"deviceId"`
	GrantID   uuid.UUID `json:"grantId"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type Device struct {
	Authorization
	ID            uuid.UUID `json:"id"`
	Revision      int64     `json:"revision"`
	Label         string    `json:"label"`
	Suffix        string    `json:"suffix"`
	Active        bool      `json:"active"`
	CreatedAt     time.Time `json:"createdAt"`
	ExpiresAt     time.Time `json:"expiresAt"`
	LastUsedAt    string    `json:"lastUsedAt,omitempty"`
	LastOperation string    `json:"lastOperation,omitempty"`
	RotatedAt     string    `json:"rotatedAt,omitempty"`
	RevokedAt     string    `json:"revokedAt,omitempty"`
}
type Devices struct {
	Enabled bool     `json:"enabled"`
	Items   []Device `json:"items"`
}
type IssueDevice struct {
	Authorization
	CommandID uuid.UUID `json:"commandId"`
	Label     string    `json:"label"`
	Days      int       `json:"days"`
	Password  string    `json:"password"`
}
type RotateDevice struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	Password         string    `json:"password"`
}
type DeviceSecret struct {
	ID        uuid.UUID `json:"id"`
	Revision  int64     `json:"revision"`
	Key       string    `json:"key"`
	ExpiresAt time.Time `json:"expiresAt"`
}
type Exchange struct {
	Authorization
	CommandID uuid.UUID `json:"commandId"`
	GrantID   uuid.UUID `json:"grantId"`
}
type AccessToken struct {
	AccessToken string    `json:"accessToken"`
	ExpiresAt   time.Time `json:"expiresAt"`
}
type RevokeAll struct {
	CommandID uuid.UUID `json:"commandId"`
}
type EmergencyRevoke struct {
	RevokeAll
	Password string `json:"password"`
	Reason   string `json:"reason"`
}
type PersonalBudget struct {
	Enabled    bool  `json:"enabled"`
	Reads      int   `json:"readsPerMinute"`
	Searches   int   `json:"searchesPerMinute"`
	Writes     int   `json:"writesPerMinute"`
	Concurrent int   `json:"concurrentDownloads"`
	DailyBytes int64 `json:"dailyBytes"`
}
type PersonalSettings struct {
	PersonalBudget
	Revision      int64     `json:"revision"`
	ChangedAt     time.Time `json:"changedAt"`
	ActiveDevices int64     `json:"activeDevices"`
	Requests      int64     `json:"requestsToday"`
	Rejected      int64     `json:"rejectedToday"`
	Bytes         int64     `json:"downloadBytesToday"`
}
type PersonalUpdate struct {
	PersonalBudget
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
}
