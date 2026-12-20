package stylepack

import (
	"fmt"
	"strings"
)

func BuildExample(target, name, displayName, title, subtitle, primary, background, surface string) FileBundle {
	name = normalizePackName(name)
	if name == "" {
		name = target + "-example"
	}
	if displayName == "" {
		displayName = name
	}
	if title == "" {
		title = displayName
	}
	if subtitle == "" {
		subtitle = "CampusOS page style pack example."
	}
	if primary == "" {
		primary = "#2563eb"
	}
	if background == "" {
		background = "#ffffff"
	}
	if surface == "" {
		surface = "#f8fafc"
	}
	scope := ScopeRootSelector(target)
	exampleCSS := fmt.Sprintf(`.cstyle-page {
  padding: 24px;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background: %s;
}
.cstyle-hero {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}
.cstyle-hero h2 {
  margin: 0;
  color: %s;
}
.cstyle-hero p {
  margin: 8px 0 0;
  color: #475569;
  line-height: 1.7;
}
.cstyle-badge {
  padding: 6px 10px;
  border-radius: 999px;
  background: %s;
  color: %s;
}
.cstyle-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
  margin-top: 18px;
}
.cstyle-grid article {
  padding: 16px;
  border-radius: 8px;
  background: %s;
}
`, background, primary, surface, primary, surface)
	exampleCSS = scope + " " + strings.ReplaceAll(exampleCSS, "\n.cstyle", "\n"+scope+" .cstyle")
	exampleCSS += fmt.Sprintf(`
@media (max-width: 720px) {
  %s .cstyle-page { padding: 16px; }
  %s .cstyle-hero { align-items: flex-start; flex-direction: column; }
  %s .cstyle-grid { grid-template-columns: minmax(0, 1fr); }
}
`, scope, scope, scope)

	files := map[string]string{
		"README.md": fmt.Sprintf(`# %s

Generated CampusOS page style pack example.

This folder follows the page-style-pack.v1 source package layout:

- style.yaml
- templates/page.html
- templates/card.html
- styles/theme.css
- assets/
- preview.png (legacy thumbnail)
- preview-desktop.png
- preview-mobile.png
- config.schema.json

New packages declare campusos.appearance-delivery/v1 and must pass the
desktop/mobile delivery checks before import or application.
`, displayName),
		"style.yaml": fmt.Sprintf(`schema_version: %s
target: %s
name: %s
version: 0.1.0
display_name: %q
author: CampusOS
description: Generated example style pack.
compatible_campusos:
  - ">=0.5.0"
delivery_contract: %s
viewport_support:
  desktop: true
  mobile: true
  mobile_breakpoint: "720px"
entry: templates/page.html
templates:
  - name: page
    path: templates/page.html
  - name: card
    path: templates/card.html
styles:
  - styles/theme.css
preview_image: preview.png
preview_images:
  desktop: preview-desktop.png
  mobile: preview-mobile.png
config_schema: config.schema.json
tokens:
  color.primary: %q
  color.text: "#1f2937"
  color.muted: "#475569"
  color.background: %q
  color.surface: %q
assets:
  - name: cover
    path: assets/cover.webp
    type: image/webp
  - name: avatar-frame
    path: assets/avatar-frame.png
    type: image/png
`, SchemaVersion, target, name, displayName, DeliveryContractV1, primary, background, surface),
		"templates/page.html": fmt.Sprintf(`<section class="cstyle-page">
  <header class="cstyle-hero">
    <div>
      <h2>%s</h2>
      <p>%s</p>
    </div>
    <span class="cstyle-badge">%s</span>
  </header>
  <div class="cstyle-grid">
    <article>
      <strong>精选内容</strong>
      <p>在这里放置主页介绍、导航入口、课程项目或社区板块说明。</p>
    </article>
    <article>
      <strong>可维护文件</strong>
      <p>修改 templates、styles、assets 和 config.schema.json 后重新校验，通过后再应用。</p>
    </article>
  </div>
</section>
`, escapeHTML(title), escapeHTML(subtitle), escapeHTML(target)),
		"templates/card.html": `<article class="cstyle-card">
  <strong>{{ title }}</strong>
  <p>{{ summary }}</p>
</article>
`,
		"config.schema.json": fmt.Sprintf(`{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "additionalProperties": false,
  "properties": {
    "title": {
      "type": "string",
      "default": %q
    },
    "subtitle": {
      "type": "string",
      "default": %q
    },
    "primary_color": {
      "type": "string",
      "title": "Primary color",
      "format": "color",
      "default": %q,
      "x-campusos-binding": "token.color.primary"
    }
  }
}
`, title, subtitle, primary),
		"preview.png":             "CampusOS style pack preview placeholder.\n",
		"preview-desktop.png":     "CampusOS desktop style pack preview placeholder.\n",
		"preview-mobile.png":      "CampusOS mobile style pack preview placeholder.\n",
		"assets/cover.webp":       "CampusOS style pack cover placeholder.\n",
		"assets/avatar-frame.png": "CampusOS avatar frame placeholder.\n",
		"styles/theme.css":        exampleCSS,
	}
	pkg, result := BuildFromFilesStrict(files)
	if !result.Valid || pkg == nil {
		pkg = &Package{}
	}
	return FileBundle{
		Filename: name + ".page-style-pack",
		Files:    files,
		Package:  *pkg,
	}
}

func escapeHTML(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;", "'", "&#39;")
	return replacer.Replace(value)
}
