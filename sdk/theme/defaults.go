package theme

// New builds an editable starter with all required fields. Call Validate
// before saving to catch an invalid slug or unsupported target.
func New(target, id string) Pack {
	p := Pack{Schema: Schema, Engine: Engine, ID: id, Target: target, Name: "校园新风格", Version: "1.0.0", Author: "Campus team", License: "All rights reserved",
		Tokens: Tokens{Accent: "#124d43", Night: "#8ae0c5", Highlight: "#ffcf73", Mode: "system", Font: "sans", Size: "normal", Density: "regular", Corners: "soft", Buttons: "rounded", Shadow: "soft", Icons: "regular", Motion: "subtle"}}
	switch target {
	case Web:
		p.Layout = Layout{Desktop: "campus", Tablet: "split", Mobile: "dock", Width: "normal", Regions: []string{"boards", "feed", "shortcuts"}, Navigation: []string{"community", "knowledge", "documents", "inbox"}}
		p.Surfaces = Surfaces{Texture: "plain", Hero: "campus", List: "rows", Reading: "normal"}
	case Admin:
		p.Layout = Layout{Desktop: "sidebar", Tablet: "rail", Mobile: "drawer", Width: "normal", Regions: []string{"community", "resources", "system"}}
		p.Surfaces = Surfaces{Texture: "plain", Records: "lines"}
	case Space:
		p.Layout = Layout{Desktop: "center", Tablet: "stack", Mobile: "stack", Width: "normal", Regions: []string{"bio", "note", "interests"}}
		p.Surfaces = Surfaces{Texture: "plain", Profile: "portrait", Hero: "campus"}
	}
	return p
}
