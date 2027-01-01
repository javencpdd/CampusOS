package api

// Operations contains aggregate maintenance signals only.
type Operations struct {
	Pending   int64        `json:"pending"`
	Latest    []Inspection `json:"latest"`
	Enabled   bool         `json:"enabled"`
	Available bool         `json:"available"`
}
