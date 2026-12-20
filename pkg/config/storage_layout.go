package config

import (
	"strings"

	"github.com/campusos/CampusOS/pkg/storagepaths"
)

// CurrentStorageLayout follows the existing runtime's effective root contract.
// Resource and retained legacy roots use the same startup Config as the modules,
// even when the deployment file was not exported into the process environment.
// This port never exports a DSN or credential value.
func (c *Config) CurrentStorageLayout() storagepaths.Layout {
	l := storagepaths.FromEnvironment()
	if c == nil {
		return l
	}
	l.Resources = deploymentPath(c.Storage.ResourceDir, storagepaths.DefaultResources)
	l.Plugins = deploymentPath(c.Storage.PluginsDir, "data/plugins")
	l.Modules = deploymentPath(c.Storage.ModulesDir, "modules")
	l.ModuleData = deploymentPath(c.Storage.ModuleDataDir, "data/module_data")
	if c.Plugin.DataDir != "" {
		l.PluginData = c.Plugin.DataDir
	}
	if c.Database.BackupDirectory != "" {
		l.DatabaseBackups = c.Database.BackupDirectory
	}
	if c.Managed.Path != "" {
		l.ManagedEnvironment = c.Managed.Path
	}
	return l
}

func deploymentPath(value, fallback string) string {
	if value = strings.TrimSpace(value); value != "" {
		return value
	}
	return fallback
}
