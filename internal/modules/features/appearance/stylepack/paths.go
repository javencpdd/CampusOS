package stylepack

import (
	"github.com/campusos/CampusOS/pkg/storagepaths"
	"path/filepath"
)

const DefaultResourceDir = storagepaths.DefaultResources

func ResourceDir() string {
	return storagepaths.ResourceDir()
}

func SourceDir(pluginName, packName string) string {
	return filepath.Join(SourceRoot(pluginName), packName)
}

func SourceRoot(pluginName string) string {
	directory := map[string]string{
		"homepage-customizer": "homepage-packs",
		"personal-space":      "space-style-packs",
		"web-theme":           "themes",
	}[pluginName]
	if directory == "" {
		directory = pluginName
	}
	return filepath.Join(ResourceDir(), directory)
}
