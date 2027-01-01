package main

import (
	"slices"
	"strings"

	"github.com/campusos/CampusOS/internal/platform/descriptor"
	"github.com/campusos/CampusOS/tools/architecture/policy"
)

const host = policy.Host

func under(path, dir string) bool { return path == dir || strings.HasPrefix(path, dir+"/") }

func domain(path string) (name, layer string) {
	if under(path, "internal/connectors") {
		return "connectors", strings.TrimPrefix(strings.TrimPrefix(path, "internal/connectors"), "/")
	}
	if under(path, "internal/extensions") {
		return "extensions", strings.TrimPrefix(strings.TrimPrefix(path, "internal/extensions"), "/")
	}
	if rest, ok := strings.CutPrefix(path, "internal/domains/"); ok {
		name, layer, _ = strings.Cut(rest, "/")
	}
	return
}

func plugin(path string) bool { return under(path, "plugins") || under(path, "examples/plugins") }

// Evaluate package edges, including imports from non-default build tags.
// A _test.go file may use fixtures but never another module's internals.
func violation(defs descriptor.Catalog, from, target string, test bool) string {
	owner, layer := domain(from)
	if owner == "extensions" && layer == "rules" && !test && target != host+"sdk/admin-plugins" && target != "context" {
		return "declarative rules import forbidden dependency"
	}
	if under(from, "internal/flows") && !test && (under(target, "github.com/jackc/pgx") || target == "database/sql") {
		return "business workflow imports a persistence driver"
	}
	if owner != "" && layer == "api" && !test &&
		(under(target, "github.com/jackc/pgx") || target == "database/sql") {
		return "public API depends on a database driver"
	}
	to, local := strings.CutPrefix(target, host)
	if !local {
		return ""
	}
	if under(from, "cmd/campusos-mcp") {
		if to == "internal/connectors/mcp" || under(to, "cmd/campusos-mcp") {
			return ""
		}
		return "MCP process cannot import host implementation"
	}
	if plugin(from) && !under(to, "sdk") && !(plugin(to) && pluginRoot(from) == pluginRoot(to)) {
		return "plugins may only use the public SDK"
	}
	if under(from, "sdk") && !under(to, "sdk") {
		return "SDK depends on host implementation"
	}
	other, dest := domain(to)
	if under(from, "internal/flows") && !test && (under(to, "internal/modules") || under(to, "internal/app") || under(to, "internal/server") || under(to, "internal/transport") || under(to, "internal/operations")) {
		return "business workflow depends on host, transport or operations"
	}
	if under(from, "internal/platform") {
		if other != "" || under(to, "internal/app") || under(to, "internal/transport") || under(to, "internal/flows") ||
			under(to, "internal/operations") || under(to, "internal/modules") {
			return "platform depends on application code"
		}
	}
	if !test && (under(from, "internal") || under(from, "cmd")) && under(to, "tests") {
		return "production code imports test support"
	}
	if other != "" && other != owner {
		if dest == "" {
			if !(from == "internal/app" || from == "internal/app/maintenance" || under(from, "tests") || under(from, "cmd/campusosctl") || under(from, "tools/performance")) {
				return "domain constructors are reserved for composition"
			}
		} else if dest != "api" {
			return "cross-domain private package"
		}
		caller := owner
		if under(from, "internal/operations/overview") {
			caller = "operations"
		}
		if caller != "" && !test && !slices.Contains(defs[caller].Requires, other) {
			return "missing dependency in module.yaml"
		}
	}
	if owner != "" {
		if under(to, "internal/app") || under(to, "internal/flows") || under(to, "internal/operations") ||
			under(to, "internal/modules") || under(to, "internal/server") || under(to, "pkg") {
			return "domain depends on orchestration or legacy implementation"
		}
		if !test {
			if owner == "connectors" && slices.Contains([]string{"webhook", "message", "mcp", "mail"}, layer) {
				if (other == owner && dest != "api" && dest != layer) || under(to, "internal/platform/db") || under(to, "internal/transport") {
					return "protocol imports connector implementation"
				}
			}
			if owner == "appearance" && to == "sdk/theme" {
				return ""
			}
			if owner == "extensions" {
				if to == "sdk/admin-plugins" {
					return ""
				}
				if other == owner && dest != "" && dest != "api" && dest != layer && layer != "" {
					allowed := map[string][]string{"grants": {"catalog"}, "install": {"catalog", "grants", "rules"}, "host": {"install"}}
					if !slices.Contains(allowed[layer], dest) {
						return "invalid extension layer dependency"
					}
				}
				if other == owner && dest == "" && layer != "" {
					return "extension adapter imports composition"
				}
			}
			if layer == "api" && (other == "" || dest != "api") {
				return "public API depends on implementation"
			}
			if layer == "internal/domain" && (other == "" || dest != "api") {
				return "domain rules depend on infrastructure"
			}
			if layer == "internal/usecase" && (dest == "internal/postgres" || dest == "internal/http" || under(to, "internal/transport")) {
				return "use case depends on a concrete adapter"
			}
		}
	}
	return ""
}

func pluginRoot(pkg string) string {
	key, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(pkg, "examples/"), "plugins/"), "/")
	return key
}
