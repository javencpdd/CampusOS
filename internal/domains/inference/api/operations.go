package api

// Operations contains aggregate maintenance signals only.
type Operations struct {
	Enabled bool  `json:"enabled"`
	Active  int64 `json:"active"`
	Unknown int64 `json:"unknown"`
}
