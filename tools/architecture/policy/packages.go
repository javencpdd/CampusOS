// Package policy defines allowed dependencies for each published binary.
// Both the architecture check and the release input exporter use this rule.
package policy

import "strings"

const Host = "github.com/campusos/CampusOS/"

func SiteCommands() []string { return []string{"cmd/server", "cmd/campusosctl"} }

// The machine client is released separately. The graph checker inspects all
// three entry points, while the server package contains only the site.
func Commands() []string { return append(SiteCommands(), "cmd/campusos-mcp") }

func ArtifactPackage(name string) bool {
	for _, scope := range []string{
		"internal/app", "internal/domains", "internal/connectors", "internal/extensions", "internal/flows",
		"internal/transport/http", "internal/operations/bootstrap", "internal/operations/backup", "internal/operations/internal/snapshot", "internal/operations/restore", "internal/operations/overview",
		"internal/platform/audit", "internal/platform/commands", "internal/platform/config", "internal/platform/credentials",
		"internal/platform/db", "internal/platform/descriptor", "internal/platform/events", "internal/platform/observability",
		"internal/platform/outbound", "internal/platform/paging", "internal/platform/version",
		"contracts/events", "migrations/modular", "sdk/theme", "sdk/admin-plugins", "sdk/strictjson",
	} {
		if name == scope || strings.HasPrefix(name, scope+"/") {
			return true
		}
	}
	return false
}
