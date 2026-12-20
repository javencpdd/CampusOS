package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoragePathsLoadDeploymentPrecedenceAndRemainStable(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, key := range []string{"RESOURCE_DIR", "PLUGINS_DIR", "MODULES_DIR", "MODULE_DATA_DIR", "CAMPUSOS_MANAGED_ENV_FILE"} {
		t.Setenv(key, "")
	}
	if err := os.WriteFile(".env", []byte("RESOURCE_DIR=\"file resources\"\nPLUGINS_DIR=file-plugins\nMODULES_DIR=file-modules\nMODULE_DATA_DIR=file-module-data\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := Load()
	layout := cfg.CurrentStorageLayout()
	if layout.Resources != "file resources" || layout.Plugins != "file-plugins" || layout.Modules != "file-modules" || layout.ModuleData != "file-module-data" {
		t.Fatal("deployment file paths ignored", layout)
	}
	t.Setenv("RESOURCE_DIR", "process-resources")
	t.Setenv("MODULE_DATA_DIR", "process-module-data")
	if cfg.CurrentStorageLayout().Resources != layout.Resources || cfg.CurrentStorageLayout().ModuleData != layout.ModuleData {
		t.Fatal("loaded path configuration changed with environment")
	}
	if got := Load().CurrentStorageLayout(); got.Resources != "process-resources" || got.ModuleData != "process-module-data" {
		t.Fatal("process override ignored", got)
	}
	managed := filepath.Join(t.TempDir(), "managed.env")
	if err := os.WriteFile(managed, []byte("RESOURCE_DIR=\"managed resources\"\nMODULE_DATA_DIR=managed-module-data\nEMAIL_SMTP_HOST=managed.example.invalid\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CAMPUSOS_MANAGED_ENV_FILE", managed)
	managedConfig := Load()
	if got := managedConfig.CurrentStorageLayout(); got.Resources != "process-resources" || got.ModuleData != "process-module-data" || got.Plugins != layout.Plugins || managedConfig.Email.SMTPHost != "managed.example.invalid" {
		t.Fatal("deployment paths must remain outside the managed runtime whitelist", got)
	}
}

func TestProgrammaticStorageLayoutUsesExplicitPathsAndStableDefaults(t *testing.T) {
	t.Setenv("RESOURCE_DIR", "environment-must-not-override-config")
	cfg := &Config{Storage: StorageConfig{ResourceDir: "explicit resources", ModulesDir: "compiled modules", ModuleDataDir: "retained module data", PluginsDir: "retained plugins"}}
	layout := cfg.CurrentStorageLayout()
	if layout.Resources != "explicit resources" || layout.Modules != "compiled modules" || layout.ModuleData != "retained module data" || layout.Plugins != "retained plugins" {
		t.Fatal(layout)
	}
	if got := (&Config{}).CurrentStorageLayout(); got.Resources != "data/resources" || got.Modules != "modules" || got.ModuleData != "data/module_data" || got.Plugins != "data/plugins" {
		t.Fatal("programmatic defaults are not stable", got)
	}
}
