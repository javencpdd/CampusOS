package main

import (
	"fmt"
	"strings"

	"github.com/campusos/CampusOS/tools/architecture/policy"
)

// Keep production and test dependencies separate. A package is allowed to
// coexist with the installed service without linking it into a release.
type imports map[string][]string

func (edges imports) checkArtifact(entry string) error {
	seen := map[string]bool{}
	var visit func(string) error
	visit = func(name string) error {
		if seen[name] {
			return nil
		}
		seen[name] = true
		children, ok := edges[name]
		if !ok {
			return fmt.Errorf("incomplete build graph for %s at %s", entry, name)
		}
		for _, dep := range children {
			target, local := strings.CutPrefix(dep, host)
			if !local {
				continue
			}
			if !policy.ArtifactPackage(target) {
				return fmt.Errorf("%s links a package outside the modular release: %s -> %s", entry, name, target)
			}
			if err := visit(target); err != nil {
				return err
			}
		}
		return nil
	}
	return visit(entry)
}
