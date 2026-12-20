package stylepack

import (
	"encoding/json"
	"fmt"

	"github.com/campusos/CampusOS/internal/safehtml"
	"math"
	"path"
	"regexp"
	"strings"
)

func ValidateCSS(input string) ValidationResult {
	var result ValidationResult
	css := strings.TrimSpace(input)
	if css == "" {
		return ValidationResult{Valid: true}
	}
	if len(css) > MaxCSSBytes {
		result.addError(fmt.Sprintf("css must not exceed %d bytes", MaxCSSBytes))
		return result.finish()
	}
	lower := strings.ToLower(css)
	blocked := []string{
		"<",
		">",
		"@import",
		"expression(",
		"javascript:",
		"vbscript:",
		"data:",
		"behavior:",
		"-moz-binding",
		"position:fixed",
		"position: sticky",
		"position:sticky",
		"url(",
	}
	for _, marker := range blocked {
		if strings.Contains(lower, marker) {
			result.addError("css contains unsafe content: " + marker)
		}
	}
	if strings.Count(css, "{") != strings.Count(css, "}") {
		result.addError("css braces are not balanced")
	}
	return result.finish()
}

func validateAppLayout(manifest Manifest, files map[string][]byte, result *ValidationResult) {
	if manifest.SchemaVersion != AppSchemaVersion {
		if manifest.Layout != nil || len(manifest.SurfaceOverrides) > 0 {
			result.addError("layout and surface_overrides require campusos.app-style-pack.v2")
		}
		return
	}
	if manifest.Target != TargetWeb {
		result.addError("campusos.app-style-pack.v2 currently requires target web")
	}
	if manifest.Layout == nil {
		result.addError("campusos.app-style-pack.v2 requires layout")
		return
	}
	layout := manifest.Layout
	if layout.Mode != "full" && layout.Mode != "contained" {
		result.addError("layout.mode must be full or contained")
	}
	if layout.HeaderMode != "sticky" && layout.HeaderMode != "static" && layout.HeaderMode != "overlay" {
		result.addError("layout.header_mode must be sticky, static or overlay")
	}
	if layout.ScrollMode != "page" && layout.ScrollMode != "content" {
		result.addError("layout.scroll_mode must be page or content")
	}
	if layout.AnimationPreset != "" && layout.AnimationPreset != "none" && layout.AnimationPreset != "fade" && layout.AnimationPreset != "reveal" && layout.AnimationPreset != "parallax" {
		result.addError("layout.animation_preset is not supported")
	}
	if layout.BackgroundAsset != "" {
		validateImagePath("layout.background_asset", layout.BackgroundAsset, files, result)
		declared := false
		for _, asset := range manifest.Assets {
			if asset.Path == layout.BackgroundAsset {
				declared = true
				break
			}
		}
		if !declared {
			result.addError("layout.background_asset must be declared in assets")
		}
	}
	seen := map[string]bool{}
	for _, override := range manifest.SurfaceOverrides {
		if !strings.Contains(override.SurfaceID, ".") || seen[override.SurfaceID] {
			result.addError("surface_overrides require unique namespaced surface_id")
		}
		seen[override.SurfaceID] = true
		if override.Region == "page-outlet" || override.Region == "safety" {
			result.addError("surface override cannot replace required host regions")
		}
	}
}

func validateHTMLFile(field, value string, files map[string][]byte, result *ValidationResult, seen map[string]struct{}) {
	if err := validateFilePath(value); err != nil {
		result.addError(field + ": " + err.Error())
		return
	}
	if strings.ToLower(path.Ext(value)) != ".html" {
		result.addError(field + " must point to an html file")
		return
	}
	data, ok := files[value]
	if !ok {
		result.addError(field + " file is missing: " + value)
		return
	}
	seen[value] = struct{}{}
	htmlResult := safehtml.Validate(string(data))
	result.addSafeHTMLPrefixed(field+": ", htmlResult)
}

func validateCSSFile(field, value, target string, files map[string][]byte, result *ValidationResult, seen map[string]struct{}) {
	if err := validateFilePath(value); err != nil {
		result.addError(field + ": " + err.Error())
		return
	}
	if strings.ToLower(path.Ext(value)) != ".css" {
		result.addError(field + " must point to a css file: " + value)
		return
	}
	data, ok := files[value]
	if !ok {
		result.addError(field + " file is missing: " + value)
		return
	}
	seen[value] = struct{}{}
	cssResult := ValidateCSS(string(data))
	result.addPrefixed("css "+value+": ", cssResult)
	if cssResult.Valid {
		result.addPrefixed("css "+value+": ", ValidateCSSScope(target, string(data)))
	}
}

func validateImagePath(field, value string, files map[string][]byte, result *ValidationResult) {
	if err := validateFilePath(value); err != nil {
		result.addError(field + ": " + err.Error())
		return
	}
	if !allowedImageExtension(value) {
		result.addError(field + " must point to png, jpg, jpeg or webp")
		return
	}
	if _, ok := files[value]; !ok {
		result.addError(field + " file is missing: " + value)
	}
}

func validateConfigSchemaPath(field, value string, manifest Manifest, files map[string][]byte, result *ValidationResult) {
	if err := validateFilePath(value); err != nil {
		result.addError(field + ": " + err.Error())
		return
	}
	if value != "config.schema.json" {
		result.addError(field + " must point to config.schema.json")
		return
	}
	data, ok := files[value]
	if !ok {
		result.addError(field + " file is missing: " + value)
		return
	}
	var schema map[string]interface{}
	if err := json.Unmarshal(data, &schema); err != nil {
		result.addError(field + " cannot be parsed as json")
		return
	}
	if schemaType, ok := schema["type"].(string); ok && schemaType != "object" {
		result.addError(field + ` type must be "object"`)
	}
	properties, ok := schema["properties"].(map[string]interface{})
	if !ok {
		result.addError(field + " properties must be an object")
		return
	}
	if len(properties) > 32 {
		result.addError(field + " must not contain more than 32 configurable properties")
	}
	for key, raw := range properties {
		property, ok := raw.(map[string]interface{})
		if !ok {
			result.addError(field + ".properties." + key + " must be an object")
			continue
		}
		validateConfigProperty(field+".properties."+key, property, manifest, result)
	}
	effectiveTokens := copyTokens(manifest.Tokens)
	for _, raw := range properties {
		property, _ := raw.(map[string]interface{})
		binding, _ := property["x-campusos-binding"].(string)
		defaultValue, ok := property["default"].(string)
		if ok && strings.HasPrefix(binding, "token.") {
			effectiveTokens[strings.TrimPrefix(binding, "token.")] = defaultValue
		}
	}
	validateTokenContrast(effectiveTokens, result)
}

func validateConfigProperty(field string, property map[string]interface{}, manifest Manifest, result *ValidationResult) {
	propertyType, _ := property["type"].(string)
	switch propertyType {
	case "string", "number", "integer", "boolean":
	default:
		result.addError(field + " type must be string, number, integer or boolean")
	}
	if defaultValue, ok := property["default"]; ok && !validConfigValue(propertyType, defaultValue, property) {
		result.addError(field + " default does not match its type, range, enum or format")
	}
	binding, _ := property["x-campusos-binding"].(string)
	binding = strings.TrimSpace(binding)
	if binding == "" {
		result.addWarning(field + " has no x-campusos-binding and is informational only")
		return
	}
	if strings.HasPrefix(binding, "token.") {
		key := strings.TrimPrefix(binding, "token.")
		if _, ok := manifest.Tokens[key]; !ok {
			result.addError(field + " binds an undeclared token: " + key)
		}
		return
	}
	if manifest.Layout == nil {
		result.addError(field + " layout binding requires campusos.app-style-pack.v2")
		return
	}
	switch binding {
	case "layout.overlay", "layout.background_asset", "layout.page_padding", "layout.content_width":
	default:
		result.addError(field + " has unsupported x-campusos-binding: " + binding)
		return
	}
	if binding == "layout.background_asset" {
		values, ok := property["enum"].([]interface{})
		if !ok || len(values) == 0 {
			result.addError(field + " background asset binding requires a non-empty enum")
			return
		}
		allowed := map[string]struct{}{"": {}}
		if manifest.PreviewImage != "" {
			allowed[manifest.PreviewImage] = struct{}{}
		}
		for _, asset := range manifest.Assets {
			allowed[asset.Path] = struct{}{}
		}
		for _, value := range values {
			candidate, ok := value.(string)
			if !ok {
				result.addError(field + " background asset enum must contain strings")
				continue
			}
			if _, ok := allowed[candidate]; !ok {
				result.addError(field + " references an undeclared background asset: " + candidate)
			}
		}
	}
}

func validConfigValue(propertyType string, value interface{}, property map[string]interface{}) bool {
	if values, ok := property["enum"].([]interface{}); ok && len(values) > 0 {
		found := false
		for _, candidate := range values {
			if fmt.Sprint(candidate) == fmt.Sprint(value) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	switch propertyType {
	case "string":
		text, ok := value.(string)
		if !ok || len(text) > 120 || strings.ContainsAny(text, "{};<>") || regexp.MustCompile(`(?i)url\s*\(|javascript:|data:`).MatchString(text) {
			return false
		}
		if property["format"] == "color" {
			return regexp.MustCompile(`(?i)^#[0-9a-f]{6}([0-9a-f]{2})?$|^rgba?\(\s*[\d.]+\s*,\s*[\d.]+\s*,\s*[\d.]+(?:\s*,\s*[\d.]+)?\s*\)$`).MatchString(text)
		}
		return true
	case "number", "integer":
		number, ok := value.(float64)
		if !ok || (propertyType == "integer" && number != math.Trunc(number)) {
			return false
		}
		if minimum, ok := property["minimum"].(float64); ok && number < minimum {
			return false
		}
		if maximum, ok := property["maximum"].(float64); ok && number > maximum {
			return false
		}
		return true
	case "boolean":
		_, ok := value.(bool)
		return ok
	default:
		return false
	}
}
