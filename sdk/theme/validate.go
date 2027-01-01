package theme

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	identifier = regexp.MustCompile("^[a-z][a-z0-9-]{1,39}$")
	revision   = regexp.MustCompile(`^(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})$`)
	color      = regexp.MustCompile("^#[0-9a-f]{6}$")
)

func VersionCode(version string) (int, error) {
	parts := revision.FindStringSubmatch(version)
	if parts == nil {
		return 0, fmt.Errorf("version: expected major.minor.patch (0–999)")
	}
	n := 0
	for _, part := range parts[1:] {
		v, _ := strconv.Atoi(part)
		n = n*1000 + v
	}
	return n, nil
}

func textOK(s string, limit int) bool {
	return s != "" && strings.TrimSpace(s) == s && utf8.ValidString(s) && utf8.RuneCountInString(s) <= limit &&
		strings.IndexFunc(s, func(r rune) bool {
			return r == utf8.RuneError || !unicode.IsPrint(r) || unicode.Is(unicode.Bidi_Control, r) || r == '<' || r == '>'
		}) < 0
}

func luminance(hex string) float64 {
	n, _ := strconv.ParseUint(hex[1:], 16, 24)
	linear := func(v uint64) float64 {
		c := float64(v&255) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(n>>16) + 0.7152*linear(n>>8) + 0.0722*linear(n)
}

func oneOf(v string, choices ...string) bool { return slices.Contains(choices, v) }
func permutation(items []string, allowed ...string) bool {
	if len(items) != len(allowed) {
		return false
	}
	for _, v := range allowed {
		if !slices.Contains(items, v) {
			return false
		}
	}
	return true
}

// Validate checks all fields even when a specific device cannot render them.
func Validate(p Pack) error {
	if p.Schema != Schema || p.Engine != Engine {
		return fmt.Errorf("incompatible schema or engine")
	}
	if !identifier.MatchString(p.ID) || !textOK(p.Name, 24) || !textOK(p.Author, 48) || !textOK(p.License, 48) || p.Description != "" && !textOK(p.Description, 160) {
		return fmt.Errorf("invalid package metadata")
	}
	if _, err := VersionCode(p.Version); err != nil {
		return err
	}
	t := p.Tokens
	if !color.MatchString(t.Accent) || !color.MatchString(t.Night) || !color.MatchString(t.Highlight) {
		return fmt.Errorf("colors: expected lowercase #rrggbb")
	}
	if 1.05/(luminance(t.Accent)+.05) < 6 || (luminance(t.Night)+.05)/(luminance("#192630")+.05) < 7 {
		return fmt.Errorf("insufficient light or dark contrast")
	}
	if !oneOf(t.Mode, "light", "dark", "system") || !oneOf(t.Font, "sans", "serif", "editorial") || !oneOf(t.Size, "normal", "large") ||
		!oneOf(t.Density, "compact", "regular", "airy") || !oneOf(t.Corners, "soft", "compact", "square") ||
		!oneOf(t.Buttons, "rounded", "pill") || !oneOf(t.Shadow, "none", "soft", "raised") ||
		!oneOf(t.Icons, "fine", "regular", "bold") || !oneOf(t.Motion, "none", "subtle", "lively") {
		return fmt.Errorf("unsupported design token")
	}
	l, s := p.Layout, p.Surfaces
	if !oneOf(l.Width, "narrow", "normal", "wide") || !oneOf(s.Texture, "plain", "grid", "dots", "glow") {
		return fmt.Errorf("invalid content width or texture")
	}
	switch p.Target {
	case Web:
		if !oneOf(l.Desktop, "campus", "portal", "reader", "gallery", "forum", "stream") ||
			!oneOf(l.Tablet, "stack", "split") || !oneOf(l.Mobile, "dock", "drawer") ||
			!permutation(l.Regions, "boards", "feed", "shortcuts") || !permutation(l.Navigation, "community", "knowledge", "documents", "inbox") ||
			!oneOf(s.Hero, "campus", "books", "orbit", "minimal", "poster") || !oneOf(s.List, "rows", "cards", "compact", "masonry", "feature") ||
			!oneOf(s.Reading, "normal", "focus", "roomy") || s.Profile != "" || s.Records != "" {
			return fmt.Errorf("invalid web layout or surface")
		}
	case Admin:
		if !oneOf(l.Desktop, "sidebar", "top") || !oneOf(l.Tablet, "rail", "stack") || l.Mobile != "drawer" || l.Width == "narrow" ||
			!permutation(l.Regions, "community", "resources", "system") || l.Navigation != nil || s.Texture != "plain" ||
			!oneOf(s.Records, "lines", "zebra", "cards") || s.Profile != "" || s.Hero != "" || s.List != "" || s.Reading != "" ||
			t.Motion == "lively" || p.Artwork != "" || p.Logo != "" {
			return fmt.Errorf("admin overrides a protected region")
		}
	case Space:
		if !oneOf(l.Desktop, "center", "split") || l.Tablet != "stack" || l.Mobile != "stack" ||
			!permutation(l.Regions, "bio", "note", "interests") || l.Navigation != nil ||
			!oneOf(s.Profile, "portrait", "postcard", "journal") || !oneOf(s.Hero, "campus", "books", "orbit", "minimal", "poster") ||
			s.List != "" || s.Reading != "" || s.Records != "" || p.Logo != "" {
			return fmt.Errorf("invalid space layout or surface")
		}
	default:
		return fmt.Errorf("unknown target")
	}
	if err := imageOK(p.Artwork, MaxArtBytes, 1600, 960); err != nil {
		return fmt.Errorf("artwork: %w", err)
	}
	if err := imageOK(p.Logo, MaxLogoBytes, 384, 384); err != nil {
		return fmt.Errorf("logo: %w", err)
	}
	b, err := json.Marshal(p)
	if err != nil || len(b) > MaxBytes {
		return fmt.Errorf("package exceeds %d bytes", MaxBytes)
	}
	return nil
}
