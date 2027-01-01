package api

import "github.com/google/uuid"

// Trial is a single explicit owner request. No forum resource, conversation,
// plugin, credential, URL or model override is accepted from the caller.
type Trial struct {
	SceneID string `json:"sceneId"`
	Change
	TargetDigest string `json:"targetDigest"`
	Prompt       string `json:"prompt"`
	Confirmed    bool   `json:"confirmed"`
}

type Result struct {
	ID     uuid.UUID `json:"id"`
	Text   string    `json:"text,omitempty"`
	State  string    `json:"state"`
	Replay bool      `json:"replay"`
}
