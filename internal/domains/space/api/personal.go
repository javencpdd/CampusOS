package api

import "github.com/google/uuid"

// No avatar, visibility or appearance fields may be updated through this API.
type PersonalProfile struct {
	Revision    int64  `json:"revision"`
	DisplayName string `json:"displayName"`
	Bio         string `json:"bio"`
}
type PatchProfile struct {
	CommandID        uuid.UUID `json:"commandId"`
	ExpectedRevision int64     `json:"expectedRevision"`
	DisplayName      *string   `json:"displayName,omitempty"`
	Bio              *string   `json:"bio,omitempty"`
}
