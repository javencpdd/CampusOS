package storagepaths

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) Layout {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, key := range []string{"PLUGINS_DIR", "PLUGIN_DATA_DIR", "MODULES_DIR", "MODULE_DATA_DIR", "RESOURCE_DIR", "MIGRATIONS_DIR", "CAMPUSOS_DATABASE_BACKUP_DIR", "CAMPUSOS_MANAGED_ENV_FILE", "KNOWLEDGE_PRIVATE_KEY_DIR"} {
		t.Setenv(key, "")
	}
	for _, dir := range []string{"migrations", "modules"} {
		if e := os.Mkdir(dir, 0700); e != nil {
			t.Fatal(e)
		}
	}
	return FromEnvironment()
}
func TestDefaultLayoutAndReadOnlyMissingPaths(t *testing.T) {
	l := fixture(t)
	if e := l.ValidateSources(); e != nil {
		t.Fatal(e)
	}
	if e := l.ValidateBackupDirectory("backups/database/dev"); e != nil {
		t.Fatal(e)
	}
	if e := l.ValidateRestoreRoot("data"); e != nil {
		t.Fatal(e)
	}
	sources, e := l.Describe()
	if e != nil || len(sources) != 10 {
		t.Fatal("default archive source map", e)
	}
	for _, path := range []string{"data", "backups"} {
		if _, e = os.Stat(path); !os.IsNotExist(e) {
			t.Fatal("read-only inspection created a directory")
		}
	}
}
func TestBackupRejectsDataPublicPrivateAncestorAndSymlinkAliases(t *testing.T) {
	l := fixture(t)
	for _, path := range []string{"data", "data/backups", "data/resources/export", "data/personal-space/export", "modules/export", ".", "backups/../../"} {
		if e := l.ValidateBackupDirectory(path); e == nil {
			t.Fatal("unsafe backup output accepted", path)
		}
	}
	if e := os.MkdirAll("data/personal-space", 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink("data/personal-space", "looks-private"); e != nil {
		t.Skip("symlinks unavailable")
	}
	if e := l.ValidateBackupDirectory("looks-private/new/export"); e == nil {
		t.Fatal("symlink-alias output entered User Storage")
	}
	if _, e := os.Stat("data/personal-space/new"); !os.IsNotExist(e) {
		t.Fatal("validation wrote files")
	}
}
func TestPrivateCustodyAndSourceOwnershipAreNeverMerged(t *testing.T) {
	for _, mode := range []string{"data-key", "backup-key", "custom-resource-key", "ancestor-key", "overlapping-sources", "deployment-file"} {
		t.Run(mode, func(t *testing.T) {
			l := fixture(t)
			switch mode {
			case "data-key":
				l.PrivateKeys = "data/logs/keys"
			case "backup-key":
				l.PrivateKeys = "backups/keys"
			case "custom-resource-key":
				l.Resources = "external/public"
				l.PrivateKeys = "external/public/key-store"
			case "ancestor-key":
				l.PrivateKeys = "."
			case "overlapping-sources":
				l.Resources = l.PluginData
			case "deployment-file":
				l.Resources = "private-settings"
				l.ManagedEnvironment = "private-settings/.env"
			}
			if e := l.ValidateSources(); e == nil {
				t.Fatal("unsafe source/custody layout accepted", mode)
			}
		})
	}
	l := fixture(t)
	l.PrivateKeys = "separately-custodied"
	if e := l.ValidateSources(); e != nil {
		t.Fatal(e)
	}
	if e := l.ValidateBackupDirectory("separately-custodied/database"); e == nil {
		t.Fatal("snapshot mixed with private keys")
	}
}
func TestCustomResourceBrandingUsesCanonicalArchiveWithoutDroppingOrdinaryConfig(t *testing.T) {
	l := fixture(t)
	l.Resources = "external resources/public"
	root := filepath.Join("external resources", "config", "branding")
	if e := os.MkdirAll(root, 0700); e != nil {
		t.Fatal(e)
	}
	os.WriteFile(filepath.Join(root, "logo.png"), []byte("owned image"), 0600)
	if e := l.ValidateSources(); e != nil {
		t.Fatal(e)
	}
	got := map[string]Source{}
	for _, s := range l.Sources() {
		got[s.ID] = s
	}
	if got["local-config"].Path != "data/config" || got["branding"].Path != root || got["branding"].ArchivePath != "data/config/branding" {
		t.Fatal("custom branding displaced the ordinary configuration root")
	}
	if e := l.ValidateRestoreRoot("data"); e == nil || !strings.Contains(e.Error(), "restore_requires_path_alignment") {
		t.Fatal("silent custom-path restore accepted", e)
	}
	os.MkdirAll("data/config/branding", 0700)
	os.WriteFile("data/config/branding/old.png", []byte("retained"), 0600)
	if e := l.ValidateSources(); e == nil {
		t.Fatal("two nonempty branding roots silently merged")
	}
}
func TestCustomRecoveryRootRequiresExactTargetAlignment(t *testing.T) {
	l := fixture(t)
	l.PluginData = "external/plugin-data"
	if e := l.ValidateRecoveryRoot("data"); e == nil {
		t.Fatal("wrong startup barrier root accepted")
	}
	if e := l.ValidateRecoveryRoot("external"); e != nil {
		t.Fatal(e)
	}
	if e := l.ValidateRestoreRoot("external"); e == nil {
		t.Fatal("partial custom layout accepted for whole-site restore")
	}
}
