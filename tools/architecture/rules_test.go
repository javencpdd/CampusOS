package main

import (
	"strings"
	"testing"

	"github.com/campusos/CampusOS/internal/platform/descriptor"
)

func TestBoundariesIncludeOtherBuildsAndTests(t *testing.T) {
	defs := descriptor.Catalog{"appearance": {}, "operations": {Requires: []string{"identity"}}, "connectors": {Requires: []string{"identity"}}, "community": {Requires: []string{"identity"}}, "identity": {}, "extensions": {Requires: []string{"identity"}}}
	for _, tc := range []struct{ file, imp, want string }{
		{"internal/domains/community/internal/domain/extra_linux.go", "internal/domains/identity/internal/postgres", "private"},
		{"internal/domains/community/api/extra.go", "internal/domains/community/internal/domain", "public API"},
		{"internal/domains/appearance/api/types.go", "sdk/theme", ""},
		{"internal/domains/appearance/api/types.go", "sdk/theme/author", "public API"},
		{"sdk/theme/types.go", "internal/app", "SDK"},
		{"internal/domains/community/api/extra.go", "internal/domains/identity/api", ""},
		{"internal/domains/identity/internal/usecase/extra.go", "internal/domains/community/api", "missing dependency"},
		{"internal/domains/community/internal/usecase/alt.go", "internal/domains/identity", "constructors"},
		{"internal/platform/cache/alt_test.go", "internal/domains/community/api", "platform"},
		{"internal/platform/cache/alt.go", "internal/flows/review", "platform"},
		{"internal/flows/review/decide.go", "internal/domains/identity/api", ""},
		{"internal/flows/review/decide.go", "internal/domains/identity", "constructors"},
		{"internal/flows/review/decide.go", "internal/domains/identity/internal/postgres", "private"},
		{"internal/flows/review/decide.go", "internal/transport/http/registry", "transport"},
		{"internal/extensions/install/save.go", "internal/extensions/grants", ""},
		{"internal/extensions/catalog/list.go", "internal/extensions/install", "layer"},
		{"internal/domains/community/internal/usecase/entry.go", "internal/extensions/api", "missing dependency"},
		{"internal/flows/reviewhints/verify.go", "internal/extensions/catalog", "private"},
		{"internal/flows/reviewhints/read.go", "internal/extensions/api", ""},
		{"internal/platform/config/local.go", "internal/extensions/api", "platform"},
		{"cmd/campusos-mcp/main.go", "internal/connectors/mcp", ""},
		{"cmd/campusos-mcp/main.go", "internal/platform/db", "MCP process"},
		{"internal/platform/config/options.go", "internal/connectors/api", "platform"},
		{"internal/connectors/message/command.go", "internal/connectors/internal/postgres", "protocol"},
		{"internal/domains/community/internal/usecase/action.go", "internal/connectors/webhook", "private"},
		{"plugins/reader/main.go", "internal/transport/http/registry", "SDK"},
		{"examples/plugins/sample/extra.go", "internal/domains/identity/api", "SDK"},
		{"sdk/admin-plugins/sdk.go", "internal/platform/db", "SDK"},
		{"internal/extensions/rules/check.go", "internal/domains/identity/api", "forbidden"},
		{"internal/extensions/rules/check.go", "sdk/admin-plugins", ""},
		{"internal/extensions/api/dto.go", "sdk/admin-plugins", ""},
		{"internal/extensions/install/run.go", "internal/extensions/rules", ""},
		{"plugins/reader/main.go", "sdk/go", ""},
		{"internal/app/modules.go", "internal/domains/identity", ""},
		{"internal/app/maintenance/originals.go", "internal/domains/identity", ""},
		{"internal/operations/overview/routes.go", "internal/domains/identity/api", ""},
		{"internal/operations/overview/routes.go", "internal/domains/community/api", "missing dependency"},
		{"internal/operations/overview/routes.go", "internal/domains/identity", "composition"},
		{"internal/domains/community/module.go", "internal/operations/overview", "orchestration"},
		{"internal/domains/identity/module.go", "internal/domains/identity/internal/postgres", ""},
		{"internal/domains/community/internal/usecase/service.go", "internal/domains/community/internal/postgres", "adapter"},
		{"internal/domains/community/module.go", "tests/fixtures", "test support"},
	} {
		t.Run(tc.file+"-"+tc.imp, func(t *testing.T) {
			g := graph{defs: defs, prod: map[string]bool{}, tests: map[string]bool{}}
			source := "//go:build alternative_entry\n\npackage extra\nimport alias \"" + host + tc.imp + "\"\n"
			if err := g.file(tc.file, source); err != nil {
				t.Fatal(err)
			}
			if (tc.want == "" && len(g.failures) > 0) || (tc.want != "" && (len(g.failures) != 1 || !strings.Contains(g.failures[0], tc.want))) {
				t.Fatalf("want %q, got %v", tc.want, g.failures)
			}
			if strings.HasSuffix(tc.file, "_test.go") != (len(g.tests) == 1) {
				t.Fatal("test classification")
			}
		})
	}
}

func TestWorkflowOwnsNoDatabaseDriver(t *testing.T) {
	for _, pkg := range []string{"database/sql", "github.com/jackc/pgx/v5/pgxpool"} {
		if violation(nil, "internal/flows/review", pkg, false) == "" {
			t.Fatal(pkg)
		}
	}
}
