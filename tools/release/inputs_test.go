package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/campusos/CampusOS/tools/architecture/policy"
)

func TestReleaseSourceSelection(t *testing.T) {
	for _, name := range []string{"apps/admin/src/app/main.ts", "apps/web/src/views/New.vue", "packages/ui/src/button.css", "tools/release/main.go", "apps/admin/src/features/architecture/catalog/domains/identity.json"} {
		if !sourcePath(name) {
			t.Error("omitted source", name)
		}
	}
	for _, name := range []string{"apps/admin/.env", "apps/web/node_modules/a.ts", "apps/web/src/other.json", "apps/web/src/.config.ts", "apps/web/src/../../other.ts", "apps/admin/tests/auth.spec.ts", "apps/admin/src/app/index.test.ts", "apps/web/dist/assets/root.js", "packages/ui/src/token.key", "plugins/other/src/main.ts", "internal/modules/features/w.go", "tools/release/inputs_test.go", "web/src/main.ts"} {
		if sourcePath(name) {
			t.Error("unexpected source", name)
		}
	}
}

func TestReleaseRejectsUnknownProductionInput(t *testing.T) {
	root := filepath.ToSlash(t.TempDir())
	line := func(pkg, file string) string {
		return `{"ImportPath":"` + policy.Host + pkg + `","Dir":"` + root + "/" + pkg + `","Module":{"Main":true},"GoFiles":["` + file + `"]}`
	}
	var graph string
	for _, entry := range policy.SiteCommands() {
		graph += line(entry, "main.go")
	}
	files, err := hostInputs(filepath.FromSlash(root), graph)
	if err != nil || len(files) != len(policy.SiteCommands()) {
		t.Fatal(files, err)
	}
	for _, bad := range []string{line("internal/server", "entry.go"), line("internal/platform/version", "key.txt"), line("internal/domains/identity", "secret.env"), line("internal/app", "../main.go"), line("cmd/server", "main_test.go"), `{"Module":{"Replace":{}}}`} {
		if _, err := hostInputs(filepath.FromSlash(root), graph+bad); err == nil {
			t.Error("unexpected build dependency")
		}
	}
}

func TestExportCanonicalOrderAndSymlinks(t *testing.T) {
	base := t.TempDir()
	if err := write(base, "program.go", []byte("source")); err != nil {
		t.Fatal(err)
	}
	if err := write(base, "module.yaml", []byte("id: test\n")); err != nil {
		t.Fatal(err)
	}
	a, err := catalog(base, []string{"program.go", "module.yaml", "program.go"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := catalog(base, []string{"module.yaml", "program.go"})
	if err != nil || !slices.Equal(a, b) {
		t.Fatal("unstable catalog", err)
	}
	if err := os.Symlink(base, filepath.Join(base, "alias")); err != nil {
		t.Skip("symlinks unavailable")
	}
	if _, err := catalog(base, []string{"alias/program.go"}); err == nil {
		t.Fatal("accepted linked parent")
	}
	if _, err := inventory(base); err == nil {
		t.Fatal("accepted alias")
	}
}

func TestBuildEnvironmentDoesNotForwardInstanceSettings(t *testing.T) {
	for _, name := range []string{"CAMPUSOS_DATABASE_URL", "NODE_OPTIONS", "VITE_SETTING", "GOFLAGS", "PGPASSWORD"} {
		t.Setenv(name, "instance-specific")
	}
	b := newBuilder(t.Context(), true)
	if strings.Contains(strings.Join(b.env, "|"), "instance-specific") || !slices.Contains(b.env, "GOPROXY=off") {
		t.Fatal("incorrect environment")
	}
}

func TestFrozenExportRejectsDriftBeforeBuilding(t *testing.T) {
	base := t.TempDir()
	if err := write(base, "program.go", []byte("source")); err != nil {
		t.Fatal(err)
	}
	files, err := catalog(base, []string{"program.go"})
	if err != nil {
		t.Fatal(err)
	}
	body, err := canonical(inputs{Format: 1, Files: files})
	if err != nil {
		t.Fatal(err)
	}
	if err = write(base, inputsName, body); err != nil {
		t.Fatal(err)
	}
	b := newBuilder(t.Context(), true)
	if _, err = b.frozen(base, "incorrect"); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(base, "program.go"), []byte("changed"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err = b.frozen(base, digest(body)); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatal(err)
	}
	if err = write(base, "extra.go", []byte("extra")); err != nil {
		t.Fatal(err)
	}
	if _, err = b.frozen(base, digest(body)); err == nil || !strings.Contains(err.Error(), "unexpected files") {
		t.Fatal(err)
	}
}
