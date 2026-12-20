package stylepack

import (
	"path/filepath"
	"strings"

	"github.com/campusos/CampusOS/pkg/storagepaths"
)

const DefaultResourceDir = storagepaths.DefaultResources

func ResourceDir() string {
	return storagepaths.ResourceDir()
}

// SourceRepository pins a deployment-owned root for a module's lifetime.
// A zero value uses the default root and never consults process environment.
type SourceRepository struct{ root string }

func NewSourceRepository(resourceDir string) SourceRepository {
	root := strings.TrimSpace(resourceDir)
	if root == "" {
		root = DefaultResourceDir
	}
	return SourceRepository{root: filepath.Clean(root)}
}

func (r SourceRepository) ResourceDir() string {
	if r.root == "" {
		return DefaultResourceDir
	}
	return r.root
}

func SourceDir(pluginName, packName string) string {
	return NewSourceRepository(ResourceDir()).SourceDir(pluginName, packName)
}

func SourceRoot(pluginName string) string {
	return NewSourceRepository(ResourceDir()).SourceRoot(pluginName)
}

func (r SourceRepository) SourceDir(pluginName, packName string) string {
	return filepath.Join(r.SourceRoot(pluginName), packName)
}

func (r SourceRepository) SourceRoot(pluginName string) string {
	directory := map[string]string{
		"homepage-customizer": "homepage-packs",
		"personal-space":      "space-style-packs",
		"web-theme":           "themes",
	}[pluginName]
	if directory == "" {
		directory = pluginName
	}
	return filepath.Join(r.ResourceDir(), directory)
}
