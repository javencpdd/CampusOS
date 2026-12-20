package webtheme

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/campusos/CampusOS/internal/modules/features/appearance/stylepack"
)

func TestThemeCatalogAndAssetsUseInjectedRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), "theme resources")
	t.Setenv("RESOURCE_DIR", t.TempDir())
	bundle := stylepack.BuildExample("web", "pinned-theme", "Pinned theme", "Title", "Bio", "#2563eb", "#ffffff", "#f8fafc")
	for name, data := range bundle.Files {
		p := filepath.Join(root, "themes", "pinned-theme", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	svc := NewServiceWithResourceDir(fakeConfigSource{enabled: true}, root)
	t.Setenv("RESOURCE_DIR", t.TempDir())
	catalog, err := svc.Catalog()
	if err != nil || len(catalog.Items) != 1 || catalog.Items[0].Name != "pinned-theme" {
		t.Fatal(catalog, err)
	}
	pack, err := svc.Package("pinned-theme")
	if err != nil || pack.Manifest.Name != "pinned-theme" {
		t.Fatal(pack, err)
	}
	data, _, err := svc.Asset("pinned-theme", bundle.Package.Manifest.PreviewImages.Desktop)
	if err != nil || len(data) == 0 {
		t.Fatal("declared asset missed injected root", err)
	}
	if _, _, err := svc.Asset("pinned-theme", "../../private"); err == nil {
		t.Fatal("undeclared path accepted")
	}
}
