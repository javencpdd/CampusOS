package stylepack

import (
	"fmt"
	"path"
	"strings"
)

func validateManifest(pkg *Package, files map[string][]byte, strictDelivery bool, result *ValidationResult) {
	manifest := pkg.Manifest
	if manifest.PreviewImage == "" {
		if manifest.PreviewImages != nil && manifest.PreviewImages.Desktop != "" {
			manifest.PreviewImage = manifest.PreviewImages.Desktop
		}
	}
	if manifest.PreviewImage == "" {
		for _, candidate := range []string{"preview.png", "preview.jpg", "preview.jpeg", "preview.webp"} {
			if _, ok := files[candidate]; ok {
				manifest.PreviewImage = candidate
				break
			}
		}
	}
	if manifest.ConfigSchema == "" {
		if _, ok := files["config.schema.json"]; ok {
			manifest.ConfigSchema = "config.schema.json"
		}
	}
	pkg.Manifest = manifest

	if manifest.SchemaVersion != SchemaVersion && manifest.SchemaVersion != AppSchemaVersion {
		result.addError(fmt.Sprintf("schema_version must be %q or %q", SchemaVersion, AppSchemaVersion))
	}
	if ScopeRootSelector(manifest.Target) == "" {
		result.addError("target must be personal-space, homepage or web")
	}
	validateAppLayout(manifest, files, result)
	if !packNamePattern.MatchString(manifest.Name) {
		result.addError("name must use lowercase letters, numbers and hyphens")
	}
	if !packVersionPattern.MatchString(manifest.Version) {
		result.addError("version must be a semantic version like 0.1.0")
	}

	htmlSeen := map[string]struct{}{}
	validateHTMLFile("entry", manifest.Entry, files, result, htmlSeen)
	for i, template := range manifest.Templates {
		prefix := fmt.Sprintf("templates[%d]", i)
		if !packNamePattern.MatchString(template.Name) {
			result.addError(prefix + ".name must use lowercase letters, numbers and hyphens")
		}
		validateHTMLFile(prefix+".path", template.Path, files, result, htmlSeen)
	}
	for filePath := range files {
		if strings.ToLower(path.Ext(filePath)) == ".html" {
			if _, ok := htmlSeen[filePath]; !ok {
				validateHTMLFile("html "+filePath, filePath, files, result, htmlSeen)
			}
		}
	}

	cssSeen := map[string]struct{}{}
	for _, cssPath := range manifest.Styles {
		validateCSSFile("style", cssPath, manifest.Target, files, result, cssSeen)
	}
	for filePath := range files {
		if strings.ToLower(path.Ext(filePath)) == ".css" {
			if _, ok := cssSeen[filePath]; !ok {
				validateCSSFile("css "+filePath, filePath, manifest.Target, files, result, cssSeen)
			}
		}
	}
	if manifest.PreviewImage != "" {
		validateImagePath("preview_image", manifest.PreviewImage, files, result)
	}
	if manifest.ConfigSchema != "" {
		validateConfigSchemaPath("config_schema", manifest.ConfigSchema, manifest, files, result)
	}
	for i, asset := range manifest.Assets {
		prefix := fmt.Sprintf("assets[%d]", i)
		if !packNamePattern.MatchString(asset.Name) {
			result.addError(prefix + ".name must use lowercase letters, numbers and hyphens")
		}
		validateImagePath(prefix+".path", asset.Path, files, result)
		if asset.Type != "" && !allowedAssetType(asset.Type) {
			result.addError(prefix + ".type is not supported")
		}
	}
	validateEffect(manifest.Target, manifest.Effect, files, result)
	validateCapabilities(manifest, result)
	css := combinedStyles(manifest, files)
	validateViewportSupport(manifest, css, result)
	validateTokenContrast(manifest.Tokens, result)
	validateDeliveryContract(manifest, files, css, strictDelivery, result)
	for name := range files {
		if err := validateFilePath(name); err != nil {
			result.addError("file path: " + err.Error())
		}
		if !allowedFileExtension(name) {
			result.addError("file extension is not allowed: " + name)
		}
	}
	if len(manifest.CompatibleCampusOS) == 0 {
		result.addWarning("compatible_campusos is empty")
	}
	addRecommendedStructureWarnings(manifest, files, result)
}

func validateDeliveryContract(manifest Manifest, files map[string][]byte, css string, strict bool, result *ValidationResult) {
	if manifest.DeliveryContract == "" {
		if strict {
			result.addDeliveryError("appearance.delivery_contract_required", "", "", "appearance delivery contract v1 is required for import or application")
			return
		}
		result.DeliveryStatus = DeliveryStatusLegacyReadOnly
		result.addDeliveryWarning("appearance.legacy_readonly", "", "", "legacy style package is read-only until it declares appearance-delivery/v1")
		return
	}
	if manifest.DeliveryContract != DeliveryContractV1 {
		result.addDeliveryError("appearance.delivery_contract_unsupported", "style.yaml", "", "appearance delivery contract is unsupported")
		return
	}

	if manifest.ViewportSupport == nil || !manifest.ViewportSupport.Desktop {
		result.addDeliveryError("appearance.desktop_required", "style.yaml", "desktop", "appearance delivery requires desktop viewport support")
	}
	if manifest.ViewportSupport == nil || !manifest.ViewportSupport.Mobile {
		result.addDeliveryError("appearance.mobile_required", "style.yaml", "mobile", "appearance delivery requires mobile viewport support")
	}
	if manifest.PreviewImages == nil {
		result.addDeliveryError("appearance.dual_previews_required", "style.yaml", "", "appearance delivery requires desktop and mobile preview images")
	} else {
		validateDeliveryPreview("desktop", manifest.PreviewImages.Desktop, files, result)
		validateDeliveryPreview("mobile", manifest.PreviewImages.Mobile, files, result)
	}

	breakpoint := ""
	if manifest.ViewportSupport != nil {
		breakpoint = manifest.ViewportSupport.MobileBreakpoint
	}
	if breakpoint != "" && !responsiveBreakpointRule(breakpoint).MatchString(css) {
		result.addDeliveryError("appearance.responsive_rule_required", "styles/", "mobile", "appearance delivery requires a responsive rule for the declared mobile breakpoint")
	}
	if manifest.Effect != nil && !hasReducedMotionFallback(css) {
		result.addDeliveryError("appearance.reduced_motion_required", "styles/", "", "appearance delivery with effects requires a prefers-reduced-motion fallback")
	}
}

func validateDeliveryPreview(viewport, value string, files map[string][]byte, result *ValidationResult) {
	if value == "" {
		result.addDeliveryError("appearance.preview_"+viewport+"_required", "style.yaml", viewport, "appearance delivery requires a "+viewport+" preview image")
		return
	}
	if err := validateFilePath(value); err != nil || !allowedImageExtension(value) {
		result.addDeliveryError("appearance.preview_"+viewport+"_invalid", value, viewport, "appearance delivery preview must be a package-relative png, jpg, jpeg or webp image")
		return
	}
	if _, ok := files[value]; !ok {
		result.addDeliveryError("appearance.preview_"+viewport+"_missing", value, viewport, "appearance delivery preview image is missing")
	}
}

func validateEffect(target string, effect *Effect, files map[string][]byte, result *ValidationResult) {
	declared := map[string]struct{}{}
	if effect != nil {
		if target == TargetHomepage {
			result.addError("target homepage does not support scripts; use target web for administrator-provided sandbox effects")
		}
		if effect.Runtime != EffectRuntimeSandboxWorker {
			result.addError(fmt.Sprintf("effect.runtime must be %q", EffectRuntimeSandboxWorker))
		}
		if err := validateFilePath(effect.Entry); err != nil {
			result.addError("effect.entry: " + err.Error())
		} else if strings.ToLower(path.Ext(effect.Entry)) != ".js" {
			result.addError("effect.entry must point to a js file")
		} else if script, ok := files[effect.Entry]; !ok {
			result.addError("effect.entry file is missing: " + effect.Entry)
		} else {
			declared[effect.Entry] = struct{}{}
			result.addPrefixed("effect "+effect.Entry+": ", ValidateEffectScript(string(script)))
		}
		if effect.Source != "" {
			if err := validateFilePath(effect.Source); err != nil {
				result.addError("effect.source: " + err.Error())
			} else if strings.ToLower(path.Ext(effect.Source)) != ".ts" {
				result.addError("effect.source must point to a ts file")
			} else if _, ok := files[effect.Source]; !ok {
				result.addError("effect.source file is missing: " + effect.Source)
			} else {
				declared[effect.Source] = struct{}{}
			}
		}
	}
	for name := range files {
		ext := strings.ToLower(path.Ext(name))
		if ext != ".js" && ext != ".ts" {
			continue
		}
		if _, ok := declared[name]; !ok {
			result.addError("effect script file is not declared in style.yaml: " + name)
		}
	}
}

func validateCapabilities(manifest Manifest, result *ValidationResult) {
	allowed := map[string]map[string]struct{}{
		TargetPersonalSpace: {
			"space.profile.read": {},
			"space.posts.read":   {},
			"schedule.me.read":   {},
		},
		TargetHomepage: {},
		TargetWeb: {
			"community.threads.read": {},
			"categories.read":        {},
			"schedule.me.read":       {},
		},
	}
	for _, capability := range manifest.Capabilities {
		if _, ok := allowed[manifest.Target][capability]; !ok {
			result.addError(fmt.Sprintf("capability %q is not allowed for target %q", capability, manifest.Target))
		}
	}
	if len(manifest.Capabilities) > 0 && manifest.Effect == nil {
		result.addWarning("capabilities are declared but no sandbox effect uses the CampusStyleSDK bridge")
	}
}

func addRecommendedStructureWarnings(manifest Manifest, files map[string][]byte, result *ValidationResult) {
	recommended := map[string]string{
		"README.md":           "README.md is recommended",
		"templates/card.html": "templates/card.html is recommended for reusable card fragments",
		"preview.png":         "preview.png is recommended for style pack previews",
		"config.schema.json":  "config.schema.json is recommended for configurable style packs",
	}
	for name, message := range recommended {
		if _, ok := files[name]; !ok {
			result.addWarning(message)
		}
	}
	if len(manifest.Templates) == 0 {
		result.addWarning("style.yaml templates list is recommended")
	}
	hasAssetFiles := false
	for name := range files {
		if strings.HasPrefix(name, "assets/") {
			hasAssetFiles = true
			break
		}
	}
	if hasAssetFiles && len(manifest.Assets) == 0 {
		result.addWarning("style.yaml assets list is recommended when assets/ files are present")
	}
}
