package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/campusos/CampusOS/tools/architecture/policy"
)

const inputsName = "inputs.json"

var shared = []string{"api-client", "article-ui", "design-tokens", "http-client", "icons", "layout-engine", "review-ui", "session", "theme-engine", "theme-preview", "theme-schema", "ui", "ui-admin", "ui-web"}

// Deployment assets are enumerated explicitly. Never include neighboring
// credentials, operator configuration or database volumes.
var deployment = []string{
	"deploy/native/modular/campusos.service",
	"deploy/native/modular/instance.env.example",
	"deploy/native/modular/releases.py",
	"deploy/docker/modular/Dockerfile",
	"deploy/docker/modular/Dockerfile.dockerignore",
	"deploy/docker/modular/compose.yaml",
	"deploy/docker/modular/entrypoint.sh",
	"deploy/docker/modular/handoff.yaml",
	"deploy/docker/modular/init-db.sh",
	"deploy/docker/modular/instance.env.example",
	"deploy/docker/modular/prepare.py",
}

var officialStyles = []string{
	"resources/themes/web/campus-spring.json",
	"resources/themes/web/blue-academy.json",
	"resources/themes/web/daylight.json",
	"resources/themes/web/youth.json",
	"resources/themes/web/classic-forum.json",
	"resources/themes/web/study-night.json",
	"resources/themes/admin/admin-standard.json",
	"resources/themes/admin/admin-compact.json",
	"resources/themes/admin/admin-night.json",
	"resources/themes/personal-space/space-portrait.json",
	"resources/themes/personal-space/space-postcard.json",
	"resources/themes/personal-space/space-journal.json",
}

// Site API descriptions use the same allowlist for source and runtime. Adding a
// new audience requires explicitly packaging its reviewed public contract.
var descriptions = []string{
	"contracts/http/openapi.json", "contracts/http/web.openapi.json",
	"contracts/http/admin.openapi.json", "contracts/http/machine.openapi.json", "contracts/http/personal-v1.openapi.json",
}

func sourceFiles() []string {
	names := []string{"go.mod", "go.sum", "LICENSE",
		"tools/frontend/precompress.mjs", "apps/package.json", "apps/pnpm-lock.yaml", "apps/pnpm-workspace.yaml", "apps/tsconfig.base.json",
		// Only the importer manifest is required by the frozen workspace lock.
		"tests/browser/package.json"}
	for _, app := range []string{"apps/web", "apps/admin"} {
		for _, file := range []string{"package.json", "vite.config.ts", "tsconfig.json"} {
			names = append(names, app+"/"+file)
		}
		names = append(names, app+"/index.html", app+"/public/favicon.svg")
	}
	for _, pkg := range shared {
		names = append(names, "packages/"+pkg+"/package.json")
	}
	names = append(names, descriptions...)
	names = append(names, officialStyles...)
	return append(names, deployment...)
}

// Variable-length trees have a narrow set of accepted names. Exclude tests
// and outputs, even when they happen to be tracked in the working tree.
func sourcePath(name string) bool {
	if !valid(name) || strings.HasSuffix(name, "_test.go") || strings.Contains(name, ".test.") || strings.Contains(name, ".spec.") {
		return false
	}
	dir := path.Dir(name)
	if dir == "tools/release" || dir == "tools/architecture/policy" {
		return path.Ext(name) == ".go"
	}
	if path.Ext(name) == ".json" {
		return dir == "apps/admin/src/features/architecture/catalog/domains" || name == "apps/admin/src/features/architecture/catalog/migrations.json"
	}
	if !slices.Contains([]string{".ts", ".css", ".vue"}, path.Ext(name)) {
		return false
	}
	for _, root := range []string{"apps/admin/src/", "apps/web/src/"} {
		if strings.HasPrefix(name, root) {
			return true
		}
	}
	for _, pkg := range shared {
		if strings.HasPrefix(name, "packages/"+pkg+"/src/") {
			return true
		}
	}
	return false
}

func hostInputs(root, raw string) ([]string, error) {
	dec := json.NewDecoder(strings.NewReader(raw))
	var names []string
	seen := map[string]bool{}
	for {
		var pkg struct {
			ImportPath, Dir     string
			GoFiles, EmbedFiles []string
			Module              *struct {
				Main    bool
				Replace *struct{}
			}
		}
		err := dec.Decode(&pkg)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if pkg.Module == nil {
			continue
		}
		if pkg.Module.Replace != nil {
			return nil, fmt.Errorf("module replacement not supported for %s", pkg.ImportPath)
		}
		if !pkg.Module.Main {
			continue
		}
		name, ok := strings.CutPrefix(pkg.ImportPath, policy.Host)
		if !ok || !valid(name) || pkg.Dir != filepath.Join(root, name) || !(policy.ArtifactPackage(name) || slices.Contains(policy.SiteCommands(), name)) {
			return nil, fmt.Errorf("unexpected package in release: %s", pkg.ImportPath)
		}
		seen[name] = true
		for _, src := range append(pkg.GoFiles, pkg.EmbedFiles...) {
			if !valid(src) || strings.HasSuffix(src, "_test.go") {
				return nil, fmt.Errorf("unsafe input in %s", name)
			}
			if path.Ext(src) != ".go" && src != "module.yaml" && !(name == "migrations/modular" && path.Ext(src) == ".sql") {
				return nil, fmt.Errorf("unclassified embed %s/%s", name, src)
			}
			names = append(names, name+"/"+src)
		}
	}
	for _, name := range policy.SiteCommands() {
		if !seen[name] {
			return nil, fmt.Errorf("missing command %s", name)
		}
	}
	return names, nil
}

func (b builder) selectFiles(root string, paths []string) ([]entry, error) {
	args := []string{"list", "-mod=readonly", "-buildvcs=false", "-deps", "-json=ImportPath,Dir,GoFiles,EmbedFiles,Module"}
	for _, cmd := range policy.SiteCommands() {
		args = append(args, "./"+cmd)
	}
	raw, err := b.output(root, "go", args...)
	if err != nil {
		return nil, err
	}
	names, err := hostInputs(root, raw)
	if err != nil {
		return nil, err
	}
	names = append(names, sourceFiles()...)
	for _, name := range paths {
		if sourcePath(name) {
			names = append(names, name)
		}
	}
	return catalog(root, names)
}
