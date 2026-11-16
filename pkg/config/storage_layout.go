package config

import "github.com/campusos/CampusOS/pkg/storagepaths"

// CurrentStorageLayout follows the existing runtime's effective root contract.
// Plugin data and backup use Config; legacy resource/module paths use exported
// deployment environment. This port never exports a DSN or credential value.
func (c *Config) CurrentStorageLayout() storagepaths.Layout {
	l := storagepaths.FromEnvironment()
	if c == nil {
		return l
	}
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
