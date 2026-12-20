package stylepack

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

func responsiveBreakpointRule(breakpoint string) *regexp.Regexp {
	quoted := regexp.QuoteMeta(strings.TrimSpace(breakpoint))
	return regexp.MustCompile(`(?is)@media\s*\([^)]*max-width\s*:\s*` + quoted + `\s*\)`)
}

func hasReducedMotionFallback(css string) bool {
	return regexp.MustCompile(`(?is)@media\s*\([^)]*prefers-reduced-motion\s*:\s*reduce[^)]*\)`).MatchString(css)
}

func copyTokens(tokens map[string]string) map[string]string {
	cloned := make(map[string]string, len(tokens))
	for key, value := range tokens {
		cloned[key] = value
	}
	return cloned
}

func combinedStyles(manifest Manifest, files map[string][]byte) string {
	parts := make([]string, 0, len(manifest.Styles))
	for _, name := range manifest.Styles {
		parts = append(parts, string(files[name]))
	}
	return strings.Join(parts, "\n")
}

func validateViewportSupport(manifest Manifest, css string, result *ValidationResult) {
	support := manifest.ViewportSupport
	if support == nil {
		message := "viewport_support should declare desktop and mobile support"
		if manifest.SchemaVersion == AppSchemaVersion {
			result.addError(message)
		} else {
			result.addWarning(message)
		}
		return
	}
	if !support.Desktop || !support.Mobile {
		result.addError("viewport_support.desktop and viewport_support.mobile must both be true")
	}
	if support.MobileBreakpoint == "" {
		support.MobileBreakpoint = "720px"
	}
	if !regexp.MustCompile(`^[0-9]{2,4}px$`).MatchString(support.MobileBreakpoint) {
		result.addError("viewport_support.mobile_breakpoint must be a pixel value such as 720px")
	}
	responsiveRule := regexp.MustCompile(`(?is)@media\s*\([^)]*(max-width|min-width)[^)]*\)`)
	if support.Mobile && !responsiveRule.MatchString(css) {
		result.addError("mobile viewport support requires a responsive @media width rule")
	}
}

func validateTokenContrast(tokens map[string]string, result *ValidationResult) {
	text := firstToken(tokens, "text_color", "color.text")
	if text == "" {
		return
	}
	for _, pair := range []struct {
		name  string
		color string
	}{
		{name: "page background", color: firstToken(tokens, "page_background", "color.background")},
		{name: "surface background", color: firstToken(tokens, "surface_background", "color.surface")},
	} {
		if pair.color == "" {
			continue
		}
		ratio, ok := contrastRatio(text, pair.color)
		if ok && ratio < 4.5 {
			result.addError(fmt.Sprintf("text color contrast against %s is %.2f:1; at least 4.5:1 is required", pair.name, ratio))
		}
	}
}

func firstToken(tokens map[string]string, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(tokens[key]); value != "" {
			return value
		}
	}
	return ""
}

func contrastRatio(foreground, background string) (float64, bool) {
	fg, ok := parseHexColor(foreground)
	if !ok {
		return 0, false
	}
	bg, ok := parseHexColor(background)
	if !ok {
		return 0, false
	}
	l1, l2 := relativeLuminance(fg), relativeLuminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05), true
}

func parseHexColor(value string) ([3]float64, bool) {
	var rgb [3]float64
	value = strings.TrimPrefix(strings.TrimSpace(value), "#")
	if len(value) != 6 {
		return rgb, false
	}
	var raw [3]uint8
	if _, err := fmt.Sscanf(value, "%02x%02x%02x", &raw[0], &raw[1], &raw[2]); err != nil {
		return rgb, false
	}
	for i := range raw {
		rgb[i] = float64(raw[i]) / 255
	}
	return rgb, true
}

func relativeLuminance(rgb [3]float64) float64 {
	for i, channel := range rgb {
		if channel <= 0.04045 {
			rgb[i] = channel / 12.92
		} else {
			rgb[i] = math.Pow((channel+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*rgb[0] + 0.7152*rgb[1] + 0.0722*rgb[2]
}
