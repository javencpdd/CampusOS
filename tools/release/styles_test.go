package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/campusos/CampusOS/sdk/theme"
)

func TestOfficialStyleInputs(t *testing.T) {
	root := filepath.Join("..", "..")
	files, err := filepath.Glob(filepath.Join(root, "resources", "themes", "*", "*.json"))
	if err != nil || len(files) != len(officialStyles) {
		t.Fatal("unexpected official styles", err, files)
	}
	count := map[string]int{}
	for _, name := range files {
		relative, err := filepath.Rel(root, name)
		if err != nil || !slices.Contains(officialStyles, filepath.ToSlash(relative)) || !slices.Contains(sourceFiles(), filepath.ToSlash(relative)) {
			t.Fatal("unlisted input", name)
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		p, err := theme.Parse(data)
		if err != nil || filepath.Base(name) != p.ID+".json" || filepath.Base(filepath.Dir(name)) != p.Target {
			t.Fatal(name, err)
		}
		count[p.Target]++
	}
	if count[theme.Web] != 6 || count[theme.Admin] != 3 || count[theme.Space] != 3 {
		t.Fatal(count)
	}
	if sourcePath("resources/themes/web/arbitrary.json") {
		t.Fatal("unlisted theme selected")
	}
}
