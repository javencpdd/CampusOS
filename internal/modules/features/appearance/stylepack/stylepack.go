package stylepack

import (
	"regexp"
)

const (
	SchemaVersion    = "page-style-pack.v1"
	AppSchemaVersion = "campusos.app-style-pack.v2"
	// DeliveryContractV1 is required for newly imported or selected appearance
	// packages. Older source packages remain readable as legacy-readonly until
	// their maintainers add the contract and dual viewport previews.
	DeliveryContractV1 = "campusos.appearance-delivery/v1"

	DeliveryStatusValid          = "valid"
	DeliveryStatusLegacyReadOnly = "legacy-readonly"
	DeliveryStatusInvalid        = "invalid"

	MaxFiles = 80
	// Dual viewport previews are part of the delivery contract. 16 MiB keeps
	// packaged theme assets bounded while allowing a desktop and mobile preview
	// beside a single high-quality background image.
	MaxPackageBytes = 16 * 1024 * 1024
	MaxFileBytes    = 4 * 1024 * 1024
	MaxCSSBytes     = 20000
)

var (
	packNamePattern    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,62}$`)
	packVersionPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+){1,2}(-[a-zA-Z0-9.-]+)?$`)
)

type Manifest struct {
	SchemaVersion      string            `json:"schema_version" yaml:"schema_version"`
	Target             string            `json:"target" yaml:"target"`
	Name               string            `json:"name" yaml:"name"`
	Version            string            `json:"version" yaml:"version"`
	DisplayName        string            `json:"display_name,omitempty" yaml:"display_name,omitempty"`
	Author             string            `json:"author,omitempty" yaml:"author,omitempty"`
	Description        string            `json:"description,omitempty" yaml:"description,omitempty"`
	CompatibleCampusOS []string          `json:"compatible_campusos,omitempty" yaml:"compatible_campusos,omitempty"`
	Entry              string            `json:"entry" yaml:"entry"`
	Templates          []Template        `json:"templates,omitempty" yaml:"templates,omitempty"`
	Styles             []string          `json:"styles,omitempty" yaml:"styles,omitempty"`
	PreviewImage       string            `json:"preview_image,omitempty" yaml:"preview_image,omitempty"`
	DeliveryContract   string            `json:"delivery_contract,omitempty" yaml:"delivery_contract,omitempty"`
	PreviewImages      *PreviewImages    `json:"preview_images,omitempty" yaml:"preview_images,omitempty"`
	ConfigSchema       string            `json:"config_schema,omitempty" yaml:"config_schema,omitempty"`
	Tokens             map[string]string `json:"tokens,omitempty" yaml:"tokens,omitempty"`
	Assets             []Asset           `json:"assets,omitempty" yaml:"assets,omitempty"`
	Effect             *Effect           `json:"effect,omitempty" yaml:"effect,omitempty"`
	Capabilities       []string          `json:"capabilities,omitempty" yaml:"capabilities,omitempty"`
	Layout             *AppLayout        `json:"layout,omitempty" yaml:"layout,omitempty"`
	SurfaceOverrides   []SurfaceOverride `json:"surface_overrides,omitempty" yaml:"surface_overrides,omitempty"`
	ViewportSupport    *ViewportSupport  `json:"viewport_support,omitempty" yaml:"viewport_support,omitempty"`
}

// PreviewImages declares the evidence used by the package selector for the
// required desktop and mobile delivery targets. preview_image remains the
// backwards-compatible generic thumbnail field.
type PreviewImages struct {
	Desktop string `json:"desktop" yaml:"desktop"`
	Mobile  string `json:"mobile" yaml:"mobile"`
}

type ViewportSupport struct {
	Desktop          bool   `json:"desktop" yaml:"desktop"`
	Mobile           bool   `json:"mobile" yaml:"mobile"`
	MobileBreakpoint string `json:"mobile_breakpoint,omitempty" yaml:"mobile_breakpoint,omitempty"`
}

type AppLayout struct {
	Mode              string `json:"mode,omitempty" yaml:"mode,omitempty"`
	ContentWidth      string `json:"content_width,omitempty" yaml:"content_width,omitempty"`
	PagePadding       string `json:"page_padding,omitempty" yaml:"page_padding,omitempty"`
	HeaderMode        string `json:"header_mode,omitempty" yaml:"header_mode,omitempty"`
	ScrollMode        string `json:"scroll_mode,omitempty" yaml:"scroll_mode,omitempty"`
	BackgroundAsset   string `json:"background_asset,omitempty" yaml:"background_asset,omitempty"`
	Overlay           string `json:"overlay,omitempty" yaml:"overlay,omitempty"`
	AnimationPreset   string `json:"animation_preset,omitempty" yaml:"animation_preset,omitempty"`
	LeftSidebarWidth  string `json:"left_sidebar_width,omitempty" yaml:"left_sidebar_width,omitempty"`
	RightSidebarWidth string `json:"right_sidebar_width,omitempty" yaml:"right_sidebar_width,omitempty"`
}

type SurfaceOverride struct {
	SurfaceID string `json:"surface_id" yaml:"surface_id"`
	Variant   string `json:"variant,omitempty" yaml:"variant,omitempty"`
	Region    string `json:"region,omitempty" yaml:"region,omitempty"`
	Order     int    `json:"order,omitempty" yaml:"order,omitempty"`
}

type Effect struct {
	Runtime string `json:"runtime" yaml:"runtime"`
	Entry   string `json:"entry" yaml:"entry"`
	Source  string `json:"source,omitempty" yaml:"source,omitempty"`
}

type Template struct {
	Name string `json:"name" yaml:"name"`
	Path string `json:"path" yaml:"path"`
}

type Asset struct {
	Name string `json:"name" yaml:"name"`
	Path string `json:"path" yaml:"path"`
	Type string `json:"type" yaml:"type"`
}

type FileInfo struct {
	Path string `json:"path"`
	Size int    `json:"size"`
	Type string `json:"type"`
}

type Package struct {
	Manifest     Manifest               `json:"manifest"`
	HTML         string                 `json:"html"`
	CSS          string                 `json:"css,omitempty"`
	EffectJS     string                 `json:"effect_js,omitempty"`
	ConfigSchema map[string]interface{} `json:"config_schema,omitempty"`
	Files        []FileInfo             `json:"files,omitempty"`
	RawFiles     map[string]string      `json:"-"`
}

type ValidationResult struct {
	Valid          bool              `json:"valid"`
	DeliveryStatus string            `json:"delivery_status,omitempty"`
	Errors         []string          `json:"errors,omitempty"`
	Warnings       []string          `json:"warnings,omitempty"`
	Issues         []ValidationIssue `json:"issues,omitempty"`
}

// ValidationIssue is deliberately safe to return from APIs: it identifies a
// package-relative file and contract rule, never the host filesystem path.
type ValidationIssue struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	File     string `json:"file,omitempty"`
	Viewport string `json:"viewport,omitempty"`
}

type FileBundle struct {
	Filename string            `json:"filename"`
	Files    map[string]string `json:"files"`
	Package  Package           `json:"package"`
}

type SourcePackInfo struct {
	Name        string           `json:"name"`
	Path        string           `json:"path"`
	Target      string           `json:"target,omitempty"`
	Version     string           `json:"version,omitempty"`
	DisplayName string           `json:"display_name,omitempty"`
	Description string           `json:"description,omitempty"`
	Checksum    string           `json:"checksum,omitempty"`
	Previews    *PreviewImages   `json:"previews,omitempty"`
	Manifest    *Manifest        `json:"manifest,omitempty"`
	Validation  ValidationResult `json:"validation"`
}

type SourcePackList struct {
	Items []SourcePackInfo `json:"items"`
}
