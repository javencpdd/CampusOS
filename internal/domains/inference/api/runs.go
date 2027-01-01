package api

import (
	"github.com/google/uuid"
	"time"
)

type Records struct {
	View   string `json:"view,omitempty"`
	Cursor string `json:"cursor,omitempty"`
}

type Record struct {
	Reference
	TargetID       string    `json:"modelId"`
	AdminID        uuid.UUID `json:"adminId"`
	ProviderID     string    `json:"providerId"`
	SceneID        string    `json:"sceneId"`
	Day            string    `json:"day"`
	EvidenceID     string    `json:"evidenceId,omitempty"`
	ReviewReason   string    `json:"reviewReason,omitempty"`
	ReviewedBy     string    `json:"reviewedBy,omitempty"`
	ReviewedAt     string    `json:"reviewedAt,omitempty"`
	PolicyRevision int64     `json:"sceneRevision"`
	State          string    `json:"state"`
	Reason         string    `json:"reason"`
	InputBytes     int       `json:"inputBytes"`
	OutputBytes    int       `json:"outputBytes"`
	CreatedAt      time.Time `json:"createdAt"`
	Resolution     string    `json:"resolution"`
}

type Page struct {
	Items      []Record `json:"items"`
	NextCursor string   `json:"nextCursor,omitempty"`
}

type Review struct {
	Change
	EvidenceID string `json:"evidenceId"`
	Reason     string `json:"reason"`
	Resolution string `json:"resolution"`
}
