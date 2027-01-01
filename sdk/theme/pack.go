// Package theme defines the data-only, portable CampusOS appearance format.
// No host application, filesystem, network or plugin runtime is needed.
package theme

const (
	Schema       = "campusos.style-pack/v3"
	Engine       = "3"
	Web          = "web"
	Admin        = "admin"
	Space        = "personal-space"
	MaxBytes     = 256 << 10
	MaxArtBytes  = 144 << 10
	MaxLogoBytes = 32 << 10
)

// Pack is a single UTF-8 JSON document. The two optional assets contain raw
// base64 PNG payloads, never URLs. The ID identifies a product within Target.
type Pack struct {
	Schema      string   `json:"schema"`
	Engine      string   `json:"engine"`
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Target      string   `json:"target"`
	Version     string   `json:"version"`
	Author      string   `json:"author"`
	License     string   `json:"license"`
	Description string   `json:"description,omitempty"`
	Tokens      Tokens   `json:"tokens"`
	Layout      Layout   `json:"layout"`
	Surfaces    Surfaces `json:"surfaces"`
	Artwork     string   `json:"artwork,omitempty"`
	Logo        string   `json:"logo,omitempty"`
}

// Accent and Night are action colors against the host's fixed light/dark
// backgrounds. Highlight is decorative only, never used for text.
type Tokens struct {
	Accent    string `json:"accent"`
	Night     string `json:"night"`
	Highlight string `json:"highlight"`
	Mode      string `json:"mode"`
	Font      string `json:"font"`
	Size      string `json:"size"`
	Density   string `json:"density"`
	Corners   string `json:"corners"`
	Buttons   string `json:"buttons"`
	Shadow    string `json:"shadow"`
	Icons     string `json:"icons"`
	Motion    string `json:"motion"`
}

type Layout struct {
	Desktop    string   `json:"desktop"`
	Tablet     string   `json:"tablet"`
	Mobile     string   `json:"mobile"`
	Width      string   `json:"width"`
	Regions    []string `json:"regions"`
	Navigation []string `json:"navigation,omitempty"`
}

type Surfaces struct {
	Texture string `json:"texture"`
	Hero    string `json:"hero,omitempty"`
	List    string `json:"list,omitempty"`
	Reading string `json:"reading,omitempty"`
	Profile string `json:"profile,omitempty"`
	Records string `json:"records,omitempty"`
}
