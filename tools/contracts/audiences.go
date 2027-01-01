package main

import (
	"fmt"
	"strings"

	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

// Login and anonymous bootstrap requests belong to exactly one application,
// even though they don't require an existing session.
func audience(op registry.Operation) (string, error) {
	switch {
	case op.Audience == registry.Personal:
		return "personal-v1", nil
	case op.Audience == registry.Machine:
		return "machine", nil
	case strings.HasPrefix(op.Path, "/api/admin/"):
		return "admin", nil
	case op.Audience == registry.Guest || op.Audience == registry.User:
		return "web", nil
	default:
		return "", fmt.Errorf("unclassified operation %s", op.ID)
	}
}

func groupOperations(ops []registry.Operation) (map[string][]registry.Operation, error) {
	groups := make(map[string][]registry.Operation)
	seen := make(map[string]bool)
	for _, op := range ops {
		if seen[op.ID] {
			return nil, fmt.Errorf("duplicate operation %s", op.ID)
		}
		seen[op.ID] = true
		target, err := audience(op)
		if err != nil {
			return nil, err
		}
		groups[target] = append(groups[target], op)
	}
	return groups, nil
}
