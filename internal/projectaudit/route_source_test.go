package projectaudit

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func parseRouteFixture(t *testing.T, body string) ([]RouteContract, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "router.go")
	if err := os.WriteFile(path, []byte("package httpapi\nfunc routes() {\n"+body+"\n}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return ParseServerRoutes(path)
}

func TestRouteSourceKeepsContractsAcrossFormatting(t *testing.T) {
	compact := `public.GET("/health", userHandler.HealthCheck)
authenticated.Operation("http.plugin.v5.user.catalog").GET("/plugin-v5", d.PluginV5.Inventory(false))
admin.PermissionCode("platform.database_backup.read").Operation("http.platform.database_backup.read").GET("/platform/database-backups", d.DatabaseBackup.Read)`
	formatted := `public.GET(
    "/health", // formatting must not remove a route
    userHandler.HealthCheck,
)
authenticated.
    Operation("http.plugin.v5.user.catalog").
    GET(
        "/plugin-v5",
        (d.PluginV5.Inventory(false)),
    )
admin.PermissionCode(
    "platform.database_backup.read",
).Operation(
    "http.platform.database_backup.read",
).GET(
    "/platform/database-backups",
    d.DatabaseBackup.Read,
)`
	a, err := parseRouteFixture(t, compact)
	if err != nil {
		t.Fatal(err)
	}
	b, err := parseRouteFixture(t, formatted)
	if err != nil {
		t.Fatal(err)
	}
	for i := range a {
		a[i].SourceLine = 0
	}
	for i := range b {
		b[i].SourceLine = 0
	}
	if len(a) != 3 || !reflect.DeepEqual(a, b) {
		t.Fatalf("Go formatting changed authorization contracts: compact=%+v formatted=%+v", a, b)
	}
}

func TestRouteSourceIgnoresCommentsAndLiteralExamples(t *testing.T) {
	body := "public.GET(\"/health\", userHandler.HealthCheck)\n/*\npublic.GET(\"/fake-comment\", userHandler.HealthCheck)\n*/\n_ = `\npublic.GET(\"/fake-string\", userHandler.HealthCheck)\n`"
	routes, err := parseRouteFixture(t, body)
	if err != nil || len(routes) != 1 || routes[0].Path != "/api/v1/health" {
		t.Fatalf("non-executable text became a route: %+v %v", routes, err)
	}
}

func TestRouteSourceUsesDeclaredAudienceAndScopedAliases(t *testing.T) {
	body := `self := newOwnedGroup(v1.Group(""), registry, platformroute.AudienceAuthenticated, nil)
readOnly := self
readOnly.Operation("http.identity.admin_self.read").GET("/admin/identity/me", d.Identity.AdminDomain.Me)`
	routes, err := parseRouteFixture(t, body)
	if err != nil || len(routes) != 1 || routes[0].Audience != "authenticated" || routes[0].Handler != "d.Identity.AdminDomain.Me" {
		t.Fatalf("declared audience or handler lost: %+v %v", routes, err)
	}
}

func TestRouteSourceRejectsUnresolvedDeclarations(t *testing.T) {
	for _, declaration := range []string{
		`public.GET(dynamicPath, userHandler.HealthCheck)`,
		`public.GET("/dynamic-handler", handlers...)`,
		`public.Operation(dynamicOperation).GET("/health", userHandler.HealthCheck)`,
		`admin.PermissionCode(dynamicPermission).GET("/platform/database-backups", d.DatabaseBackup.Read)`,
		`public.UnknownModifier("unreviewed").GET("/health", userHandler.HealthCheck)`,
		`anotherGroup.GET("/health", userHandler.HealthCheck)`,
	} {
		t.Run(declaration, func(t *testing.T) {
			_, err := parseRouteFixture(t, "public.GET(\"/health\", userHandler.HealthCheck)\n"+declaration)
			if err == nil {
				t.Fatal("unsupported declaration was silently omitted or weakened")
			}
		})
	}
}

func TestCurrentRouteSourceKeepsEveryRouteWhenHealthIsWrapped(t *testing.T) {
	root, err := FindRepositoryRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "internal/transport/httpapi/router.go")
	baseline, err := ParseServerRoutes(source)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	old := `public.GET("/health", userHandler.HealthCheck)`
	if strings.Count(string(raw), old) != 1 {
		t.Fatal("health route fixture changed")
	}
	wrapped := strings.Replace(string(raw), old, "public.GET(\n\"/health\",\nuserHandler.HealthCheck,\n)", 1)
	path := filepath.Join(t.TempDir(), "router.go")
	if err = os.WriteFile(path, []byte(wrapped), 0600); err != nil {
		t.Fatal(err)
	}
	routes, err := ParseServerRoutes(path)
	if err != nil || len(routes) != len(baseline) {
		t.Fatalf("formatting silently lost a current route: before=%d after=%d err=%v", len(baseline), len(routes), err)
	}
	for i := range routes {
		routes[i].SourceLine, baseline[i].SourceLine = 0, 0
	}
	if !reflect.DeepEqual(routes, baseline) {
		t.Fatal("wrapping a route changed its contract")
	}
}
