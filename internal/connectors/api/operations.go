package api

// Operations contains aggregate maintenance signals only.
type Operations struct {
	PendingHooks int64 `json:"pendingHooks"`
	UnknownHooks int64 `json:"unknownHooks"`
	PendingMail  int64 `json:"pendingMail"`
	UnknownMail  int64 `json:"unknownMail"`
}
