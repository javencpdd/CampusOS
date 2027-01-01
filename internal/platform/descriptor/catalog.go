// Package descriptor validates the embedded module declarations before
// a service can accept traffic. No runtime directory scan is involved.
package descriptor

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

type Definition struct {
	ID       string   `yaml:"id"`
	Name     string   `yaml:"name"`
	Requires []string `yaml:"requires"`
}

type Module interface{ Descriptor() string }
type Catalog map[string]Definition

var validID = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func Load(modules ...Module) (Catalog, error) {
	out := Catalog{}
	for _, m := range modules {
		dec := yaml.NewDecoder(strings.NewReader(m.Descriptor()))
		dec.KnownFields(true)
		var d Definition
		if err := dec.Decode(&d); err != nil {
			return nil, err
		}
		if !errors.Is(dec.Decode(new(Definition)), io.EOF) || !validID.MatchString(d.ID) || strings.TrimSpace(d.Name) == "" {
			return nil, errors.New("invalid module definition")
		}
		if _, dup := out[d.ID]; dup {
			return nil, fmt.Errorf("duplicate module %q", d.ID)
		}
		out[d.ID] = d
	}
	// Check dependencies independently of the declaration order.
	active, done := map[string]bool{}, map[string]bool{}
	var visit func(string) error
	visit = func(id string) error {
		if active[id] {
			return fmt.Errorf("module dependency cycle at %s", id)
		}
		if done[id] {
			return nil
		}
		d, ok := out[id]
		if !ok {
			return fmt.Errorf("missing module %q", id)
		}
		active[id] = true
		seen := map[string]bool{}
		for _, dep := range d.Requires {
			if seen[dep] {
				return fmt.Errorf("duplicate dependency %q of %s", dep, id)
			}
			seen[dep] = true
			if err := visit(dep); err != nil {
				return err
			}
		}
		delete(active, id)
		done[id] = true
		return nil
	}
	for id := range out {
		if err := visit(id); err != nil {
			return nil, err
		}
	}
	return out, nil
}
