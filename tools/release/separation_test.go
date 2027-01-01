package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/campusos/CampusOS/tools/architecture/policy"
)

func TestReleaseExcludesPersonalRuntimeAndArchives(t *testing.T) {
	names := sourceFiles()
	for _, name := range []string{"plugins/campusos.pdf-viewer/modular/src/index.ts", "plugins/windows/example/plugin.wasm",
		"apps/windows/src/Desktop/App.cs", "archive/windows-client/v1.2.321/sources.json", "backups/source/windows-client/v1.2.321/member-plugins.zip",
		"sdk/extensions/viewer.ts", "internal/extensions/ui/frame.js"} {
		if slices.Contains(names, name) || sourcePath(name) {
			t.Errorf("retired client input accepted %s", name)
		}
	}
	for _, command := range policy.SiteCommands() {
		if strings.Contains(command, "mcp") || strings.Contains(command, "worker") || strings.Contains(command, "windows") {
			t.Errorf("unexpected service executable %q", command)
		}
	}
}

func TestDescriptionAllowlist(t *testing.T) {
	files := sourceFiles()
	seen := map[string]bool{}
	for _, name := range descriptions {
		if seen[name] || !slices.Contains(files, name) {
			t.Errorf("missing or duplicate %s", name)
		}
		seen[name] = true
	}
	for _, audience := range []string{"", "admin.", "machine.", "web.", "personal-v1."} {
		if !seen["contracts/http/"+audience+"openapi.json"] {
			t.Errorf("missing audience %q", audience)
		}
	}
}
