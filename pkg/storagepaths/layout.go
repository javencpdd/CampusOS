// Package storagepaths describes host-owned filesystem boundaries. It never
// reads file contents, creates directories, deletes data, or accepts HTTP paths.
package storagepaths

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const Contract = "campusos.storage-layout/v1"
const DefaultResources = "data/resources"
const DefaultUserFiles = "data/personal-space"

type Source struct {
	ID          string `json:"id"`
	Path        string `json:"path"`
	ArchivePath string `json:"archive_path"`
	Owner       string `json:"owner"`
	Class       string `json:"class"`
	Exists      bool   `json:"exists"`
}
type Layout struct {
	Plugins, PluginData, Modules, ModuleData, Resources string
	DatabaseBackups, ManagedEnvironment, PrivateKeys    string
}

func value(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}
func ResourceDir() string { return value("RESOURCE_DIR", DefaultResources) }

// Branding has historically been a sibling of RESOURCE_DIR. Keep that exact
// behavior, and make backup use it too instead of silently assuming data/config.
func LocalConfigDir(resources string) string { return filepath.Join(filepath.Dir(resources), "config") }
func FromEnvironment() Layout {
	return Layout{
		Plugins: value("PLUGINS_DIR", "data/plugins"), PluginData: value("PLUGIN_DATA_DIR", "data/plugin_data"),
		Modules: value("MODULES_DIR", "modules"), ModuleData: value("MODULE_DATA_DIR", "data/module_data"), Resources: ResourceDir(),
		DatabaseBackups:    value("CAMPUSOS_DATABASE_BACKUP_DIR", "backups/database"),
		ManagedEnvironment: value("CAMPUSOS_MANAGED_ENV_FILE", ""), PrivateKeys: value("KNOWLEDGE_PRIVATE_KEY_DIR", ""),
	}
}
func (l Layout) RecoveryRoot() string { return filepath.Dir(l.PluginData) }
func (l Layout) Sources() []Source {
	sources := []Source{
		{ID: "migrations", Path: value("MIGRATIONS_DIR", "migrations"), ArchivePath: "migrations", Owner: "deployment", Class: "runtime-evidence"},
		{ID: "modules", Path: l.Modules, ArchivePath: "modules", Owner: "deployment", Class: "runtime-evidence"},
		{ID: "legacy-plugins", Path: l.Plugins, ArchivePath: "data/plugins", Owner: "plugin-platform", Class: "retained-legacy"},
		{ID: "plugin-data", Path: l.PluginData, ArchivePath: "data/plugin_data", Owner: "plugin-platform", Class: "private-persistent"},
		{ID: "module-data", Path: l.ModuleData, ArchivePath: "data/module_data", Owner: "built-in-features", Class: "persistent"},
		{ID: "resources", Path: l.Resources, ArchivePath: "data/resources", Owner: "appearance", Class: "public-resources"},
		{ID: "user-files", Path: DefaultUserFiles, ArchivePath: "data/personal-space", Owner: "user-storage", Class: "private-persistent"},
		{ID: "global-images", Path: "data/images", ArchivePath: "data/images", Owner: "platform", Class: "persistent"},
		{ID: "local-config", Path: "data/config", ArchivePath: "data/config", Owner: "appearance", Class: "ordinary-config"},
		{ID: "legacy-skills", Path: "data/skills", ArchivePath: "data/skills", Owner: "deployment", Class: "retained-legacy"},
	}
	config, ce := PhysicalPath(LocalConfigDir(l.Resources))
	base, be := PhysicalPath("data/config")
	if ce != nil || be != nil || config != base {
		sources = append(sources, Source{ID: "branding", Path: filepath.Join(LocalConfigDir(l.Resources), "branding"), ArchivePath: "data/config/branding", Owner: "appearance", Class: "ordinary-config"})
	}
	return sources
}

// PhysicalPath resolves every existing ancestor, including aliases to a private
// tree, while allowing an output directory that has not been created yet.
func PhysicalPath(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" || strings.ContainsAny(raw, "\x00\r\n") {
		return "", errors.New("storage_layout.invalid_path")
	}
	abs, e := filepath.Abs(raw)
	if e != nil {
		return "", errors.New("storage_layout.invalid_path")
	}
	current := filepath.Clean(abs)
	missing := []string{}
	for {
		resolved, e := filepath.EvalSymlinks(current)
		if e == nil {
			for i := len(missing) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, missing[i])
			}
			return resolved, nil
		}
		if !os.IsNotExist(e) {
			return "", errors.New("storage_layout.unreadable_path")
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", errors.New("storage_layout.invalid_path")
		}
		missing = append(missing, filepath.Base(current))
		current = parent
	}
}
func contains(parent, child string) bool {
	rel, e := filepath.Rel(parent, child)
	return e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}
func overlap(a, b string) bool { return contains(a, b) || contains(b, a) }
func (l Layout) privateFiles() []string {
	files := []string{".env", ".env.docker", "deploy/docker/.env.dev.local"}
	if l.ManagedEnvironment != "" {
		files = append(files, l.ManagedEnvironment, l.ManagedEnvironment+".bak")
	}
	return files
}
func (l Layout) ValidateSources() error {
	if l.PrivateKeys != "" {
		vault, e := PhysicalPath(l.PrivateKeys)
		if e != nil {
			return errors.New("storage_layout.invalid_private_custody")
		}
		for _, base := range []string{"data", "backups", l.DatabaseBackups} {
			p, e := PhysicalPath(base)
			if e != nil || overlap(vault, p) {
				return errors.New("storage_layout.private_key_overlap")
			}
		}
	}

	config, ce := PhysicalPath(LocalConfigDir(l.Resources))
	base, be := PhysicalPath("data/config")
	if ce == nil && be == nil && config != base {
		if source, e := os.Stat(filepath.Join(LocalConfigDir(l.Resources), "branding")); e == nil && source.IsDir() {
			if entries, e := os.ReadDir(filepath.Join("data/config", "branding")); e == nil && len(entries) > 0 {
				return errors.New("storage_layout.conflicting_branding_roots")
			}
		}
	}
	paths := []string{}
	for _, source := range l.Sources() {
		path, e := PhysicalPath(source.Path)
		if e != nil {
			return fmt.Errorf("storage_layout.invalid_source:%s", source.ID)
		}
		if source.Class == "runtime-evidence" {
			if _, e := os.Stat(source.Path); os.IsNotExist(e) {
				return fmt.Errorf("storage_layout.required_source_missing:%s", source.ID)
			}
		}
		if i, e := os.Stat(source.Path); e == nil && !i.IsDir() {
			return fmt.Errorf("storage_layout.source_not_directory:%s", source.ID)
		} else if e != nil && !os.IsNotExist(e) {
			return fmt.Errorf("storage_layout.unreadable_source:%s", source.ID)
		}
		for _, other := range paths {
			if overlap(path, other) {
				return fmt.Errorf("storage_layout.overlapping_sources:%s", source.ID)
			}
		}
		paths = append(paths, path)
		for _, file := range l.privateFiles() {
			private, e := PhysicalPath(file)
			if e != nil {
				return errors.New("storage_layout.invalid_private_custody")
			}
			if contains(path, private) {
				return fmt.Errorf("storage_layout.deployment_file_in_source:%s", source.ID)
			}
		}
		if l.PrivateKeys != "" {
			vault, e := PhysicalPath(l.PrivateKeys)
			if e != nil || overlap(path, vault) {
				return errors.New("storage_layout.private_key_overlap")
			}
		}
	}
	return nil
}
func (l Layout) ValidateBackupDirectory(directory string) error {
	output, e := PhysicalPath(directory)
	if e != nil {
		return errors.New("storage_layout.invalid_backup_directory")
	}
	protected := append([]Source{{ID: "data-root", Path: "data"}}, l.Sources()...)
	for _, source := range protected {
		path, e := PhysicalPath(source.Path)
		if e != nil {
			return fmt.Errorf("storage_layout.invalid_source:%s", source.ID)
		}
		if overlap(output, path) {
			return fmt.Errorf("storage_layout.backup_overlaps_source:%s", source.ID)
		}
	}
	if l.PrivateKeys != "" {
		vault, e := PhysicalPath(l.PrivateKeys)
		if e != nil || overlap(output, vault) {
			return errors.New("storage_layout.backup_overlaps_private_keys")
		}
	}
	for _, file := range l.privateFiles() {
		private, e := PhysicalPath(file)
		if e != nil {
			return errors.New("storage_layout.invalid_private_custody")
		}
		if contains(output, private) {
			return errors.New("storage_layout.backup_contains_deployment_file")
		}
	}
	return nil
}

// A normalized v3 archive can only be applied when the target deployment's
// actual writable roots match its canonical data-root. Refuse silent restore
// into unused directories; no path from archive metadata controls a target.
func (l Layout) ValidateRestoreRoot(root string) error {
	wanted, e := PhysicalPath(root)
	if e != nil {
		return e
	}
	actual, e := PhysicalPath(l.RecoveryRoot())
	if e != nil || actual != wanted {
		return errors.New("storage_layout.recovery_root_mismatch")
	}
	for _, source := range l.Sources() {
		if !strings.HasPrefix(source.ArchivePath, "data/") {
			continue
		}
		actual, e := PhysicalPath(source.Path)
		if e != nil {
			return e
		}
		expected, e := PhysicalPath(filepath.Join(root, strings.TrimPrefix(source.ArchivePath, "data/")))
		if e != nil || actual != expected {
			return fmt.Errorf("storage_layout.restore_requires_path_alignment:%s", source.ID)
		}
	}
	return nil
}
func (l Layout) ValidateRecoveryRoot(root string) error {
	a, e := PhysicalPath(root)
	if e != nil {
		return e
	}
	b, e := PhysicalPath(l.RecoveryRoot())
	if e != nil || a != b {
		return errors.New("storage_layout.recovery_root_mismatch")
	}
	return nil
}
func (l Layout) Describe() ([]Source, error) {
	sources := l.Sources()
	for i := range sources {
		path, e := PhysicalPath(sources[i].Path)
		if e != nil {
			return nil, e
		}
		sources[i].Path = path
		info, e := os.Stat(path)
		if e != nil && !os.IsNotExist(e) {
			return nil, errors.New("storage_layout.unreadable_source")
		}
		sources[i].Exists = e == nil && info.IsDir()
	}
	return sources, nil
}
