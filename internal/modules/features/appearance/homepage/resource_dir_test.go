package homepage

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/campusos/CampusOS/pkg/storagepaths"
)

func TestHomepageLogoUsesInjectedRootForSaveReadAndReset(t *testing.T) {
	root := filepath.Join(t.TempDir(), "injected resources")
	other := filepath.Join(t.TempDir(), "unrelated resources")
	t.Setenv("RESOURCE_DIR", other)
	if err := os.MkdirAll(filepath.Join(root, "branding"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "branding", "default-logo.png"), testLogoPNG, 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &fakeConfigSource{enabled: true, config: map[string]interface{}{}}
	svc := NewServiceWithResourceDir(cfg, nil, root)
	t.Setenv("RESOURCE_DIR", filepath.Join(t.TempDir(), "changed resources"))
	if _, err := svc.SaveLogo(context.Background(), bytes.NewReader(testLogoPNG)); err != nil {
		t.Fatal(err)
	}
	asset, err := svc.LogoAsset(context.Background())
	if err != nil || asset.Version == "default" || len(asset.Data) == 0 {
		t.Fatal(asset, err)
	}
	logoPath := filepath.Join(storagepaths.LocalConfigDir(root), "branding", cfg.Config()[logoFileConfigKey].(string))
	if _, err := os.Stat(logoPath); err != nil {
		t.Fatal("logo stored outside injected root", err)
	}
	if _, err := svc.ResetLogo(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(logoPath); !os.IsNotExist(err) {
		t.Fatal("reset did not remove injected logo", err)
	}
	asset, err = svc.LogoAsset(context.Background())
	if err != nil || asset.Version != "default" || !bytes.Equal(asset.Data, testLogoPNG) {
		t.Fatal(asset, err)
	}
	if _, err := os.Stat(storagepaths.LocalConfigDir(other)); !os.IsNotExist(err) {
		t.Fatal("unrelated deployment directory was created", err)
	}
}
