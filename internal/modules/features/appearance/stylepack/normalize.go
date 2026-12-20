package stylepack

import (
	"crypto/sha256"
	"fmt"
	"path"
	"sort"
	"strings"
)

func NormalizeManifest(manifest Manifest) Manifest {
	manifest.SchemaVersion = strings.TrimSpace(manifest.SchemaVersion)
	manifest.Target = strings.TrimSpace(manifest.Target)
	manifest.Name = normalizePackName(manifest.Name)
	manifest.Version = strings.TrimSpace(manifest.Version)
	manifest.DisplayName = strings.TrimSpace(manifest.DisplayName)
	manifest.Author = strings.TrimSpace(manifest.Author)
	manifest.Description = strings.TrimSpace(manifest.Description)
	manifest.Entry = cleanPackPath(manifest.Entry)
	manifest.PreviewImage = cleanPackPath(manifest.PreviewImage)
	manifest.DeliveryContract = strings.TrimSpace(manifest.DeliveryContract)
	if manifest.PreviewImages != nil {
		manifest.PreviewImages.Desktop = cleanPackPath(manifest.PreviewImages.Desktop)
		manifest.PreviewImages.Mobile = cleanPackPath(manifest.PreviewImages.Mobile)
	}
	manifest.ConfigSchema = cleanPackPath(manifest.ConfigSchema)
	manifest.CompatibleCampusOS = normalizeList(manifest.CompatibleCampusOS, 10)
	manifest.Templates = normalizeTemplates(manifest.Templates, 20)
	manifest.Styles = normalizePaths(manifest.Styles, 8)
	manifest.Tokens = normalizeTokens(manifest.Tokens)
	manifest.Capabilities = normalizeList(manifest.Capabilities, 12)
	if manifest.Effect != nil {
		manifest.Effect.Runtime = strings.TrimSpace(manifest.Effect.Runtime)
		manifest.Effect.Entry = cleanPackPath(manifest.Effect.Entry)
		manifest.Effect.Source = cleanPackPath(manifest.Effect.Source)
	}
	for i := range manifest.Assets {
		manifest.Assets[i].Name = normalizePackName(manifest.Assets[i].Name)
		manifest.Assets[i].Path = cleanPackPath(manifest.Assets[i].Path)
		manifest.Assets[i].Type = strings.TrimSpace(manifest.Assets[i].Type)
	}
	return manifest
}

func validateFilePath(value string) error {
	raw := strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if strings.HasPrefix(raw, "/") || path.IsAbs(raw) {
		return fmt.Errorf("%q must be a safe relative path", value)
	}
	clean := cleanPackPath(raw)
	if clean == "" || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || path.IsAbs(clean) {
		return fmt.Errorf("%q must be a safe relative path", value)
	}
	return nil
}

func cleanPackPath(value string) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" {
		return ""
	}
	return path.Clean(strings.TrimPrefix(value, "/"))
}

func stripArchiveRoot(raw map[string][]byte) map[string][]byte {
	if _, ok := raw["style.yaml"]; ok {
		return raw
	}
	if _, ok := raw["style.yml"]; ok {
		return raw
	}
	var roots []string
	for name := range raw {
		if strings.HasSuffix(name, "/style.yaml") || strings.HasSuffix(name, "/style.yml") {
			roots = append(roots, strings.TrimSuffix(strings.TrimSuffix(name, "style.yaml"), "style.yml"))
		}
	}
	sort.Strings(roots)
	if len(roots) == 0 {
		return raw
	}
	root := roots[0]
	stripped := map[string][]byte{}
	for name, data := range raw {
		if strings.HasPrefix(name, root) {
			stripped[strings.TrimPrefix(name, root)] = data
		}
	}
	return stripped
}

func normalizePaths(values []string, limit int) []string {
	seen := map[string]struct{}{}
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		value = cleanPackPath(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
		if len(normalized) >= limit {
			break
		}
	}
	return normalized
}

func normalizeTemplates(values []Template, limit int) []Template {
	seen := map[string]struct{}{}
	normalized := make([]Template, 0, len(values))
	for _, value := range values {
		value.Path = cleanPackPath(value.Path)
		value.Name = normalizePackName(value.Name)
		if value.Path == "" {
			continue
		}
		if value.Name == "" {
			base := strings.TrimSuffix(path.Base(value.Path), path.Ext(value.Path))
			value.Name = normalizePackName(base)
		}
		key := value.Name + "\x00" + value.Path
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		normalized = append(normalized, value)
		if len(normalized) >= limit {
			break
		}
	}
	return normalized
}

func normalizeList(values []string, limit int) []string {
	seen := map[string]struct{}{}
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
		if len(normalized) >= limit {
			break
		}
	}
	return normalized
}

func normalizeTokens(tokens map[string]string) map[string]string {
	if len(tokens) == 0 {
		return nil
	}
	normalized := map[string]string{}
	for key, value := range tokens {
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key != "" && value != "" {
			normalized[key] = value
		}
	}
	return normalized
}

func normalizePackName(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	lastHyphen := false
	for _, r := range value {
		valid := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if valid {
			builder.WriteRune(r)
			lastHyphen = false
			continue
		}
		if !lastHyphen && builder.Len() > 0 {
			builder.WriteByte('-')
			lastHyphen = true
		}
		if builder.Len() >= 63 {
			break
		}
	}
	return strings.Trim(builder.String(), "-")
}

func allowedFileExtension(name string) bool {
	if name == "config.schema.json" || name == "resource.json" {
		return true
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".yaml", ".yml", ".md", ".html", ".css", ".js", ".ts", ".png", ".jpg", ".jpeg", ".webp":
		return true
	default:
		return false
	}
}

func allowedImageExtension(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".webp":
		return true
	default:
		return false
	}
}

func allowedAssetType(assetType string) bool {
	switch strings.ToLower(strings.TrimSpace(assetType)) {
	case "image/png", "image/jpeg", "image/webp":
		return true
	default:
		return false
	}
}

func fileType(name string) string {
	if name == "config.schema.json" {
		return "application/schema+json"
	}
	if name == "resource.json" {
		return "application/json"
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".html":
		return "text/html"
	case ".css":
		return "text/css"
	case ".js":
		return "text/javascript"
	case ".ts":
		return "text/typescript"
	case ".md":
		return "text/markdown"
	case ".yaml", ".yml":
		return "application/yaml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}

func clonePreviewImages(value *PreviewImages) *PreviewImages {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

// packageChecksum gives catalog consumers stable package evidence without
// exposing an absolute source directory. It deliberately excludes no files:
// a preview, manifest or source asset change all changes the checksum.
func packageChecksum(files map[string]string) string {
	if len(files) == 0 {
		return ""
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	hash := sha256.New()
	for _, name := range names {
		_, _ = hash.Write([]byte(name))
		_, _ = hash.Write([]byte{0})
		_, _ = hash.Write([]byte(files[name]))
		_, _ = hash.Write([]byte{0})
	}
	return fmt.Sprintf("sha256:%x", hash.Sum(nil))
}
