package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/campusos/CampusOS/tools/architecture/policy"
)

type dependency struct {
	Name         string
	Version      string
	Path         string
	Dependencies map[string]dependency
}

func (b builder) dependencies(src string) (map[string]string, error) {
	dirs := map[string]string{}
	args := []string{"list", "-deps", "-mod=readonly", "-buildvcs=false", "-f", `{{if and .Module (not .Module.Main)}}{{.Module.Path}}@{{.Module.Version}} {{.Module.Dir}}{{end}}`}
	for _, cmd := range policy.SiteCommands() {
		args = append(args, "./"+cmd)
	}
	raw, err := b.output(src, "go", args...)
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(raw, "\n") {
		name, dir, ok := strings.Cut(line, " ")
		if !ok || dir == "" {
			return nil, errors.New("missing Go module metadata")
		}
		dirs["go:"+name] = dir
	}
	raw, err = b.output(filepath.Join(src, "apps"), "pnpm", "-r", "list", "--prod", "--depth", "Infinity", "--json")
	if err != nil {
		return nil, err
	}
	var projects []dependency
	if err := json.Unmarshal([]byte(raw), &projects); err != nil {
		return nil, err
	}
	var visit func(dependency)
	visit = func(p dependency) {
		for name, sub := range p.Dependencies {
			// Workspace projects are listed separately.
			if strings.HasPrefix(sub.Version, "link:") {
				continue
			}
			dirs["npm:"+name+"@"+sub.Version] = sub.Path
			visit(sub)
		}
	}
	for _, p := range projects {
		if p.Name != "@campusos/browser" {
			visit(p)
		}
	}
	return dirs, nil
}

func notices(dirs map[string]string) ([]string, []byte, error) {
	keys := slices.Sorted(maps.Keys(dirs))
	var text bytes.Buffer
	for _, name := range keys {
		dir := dirs[name]
		fmt.Fprintf(&text, "\n=== %s ===\n\n", name)
		files, err := os.ReadDir(dir)
		if err != nil {
			return nil, nil, err
		}
		found := false
		for _, f := range files {
			leaf := strings.ToLower(f.Name())
			if !(strings.HasPrefix(leaf, "license") || strings.HasPrefix(leaf, "notice") || strings.HasPrefix(leaf, "copying")) || !f.Type().IsRegular() {
				continue
			}
			content, err := os.ReadFile(filepath.Join(dir, f.Name()))
			if err != nil {
				return nil, nil, err
			}
			text.Write(content)
			text.WriteByte('\n')
			found = true
		}
		if !found {
			var pkg struct{ License string }
			body, err := os.ReadFile(filepath.Join(dir, "package.json"))
			if err != nil || json.Unmarshal(body, &pkg) != nil || pkg.License == "" {
				return nil, nil, fmt.Errorf("no license metadata: %s", name)
			}
			fmt.Fprintln(&text, "Declared license:", pkg.License)
		}
	}
	return keys, text.Bytes(), nil
}
