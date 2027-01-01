package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPrivateDirectoryIsolation(t *testing.T) {
	root := t.TempDir()
	web := filepath.Join(root, "web")
	if err := os.MkdirAll(web, 0700); err != nil {
		t.Fatal(err)
	}
	c := Config{DataDir: filepath.Join(root, "private"), WebDist: web}
	if err := c.dataRoots(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{web, root, filepath.Join(web, "assets", "originals")} {
		c.DataDir = path
		if c.dataRoots() == nil {
			t.Fatal("allowed static and data overlap")
		}
	}
	if runtime.GOOS != "windows" {
		if err := os.Symlink(web, filepath.Join(root, "public")); err != nil {
			t.Fatal(err)
		}
		c.DataDir = filepath.Join(root, "public", "assets", "data")
		if c.dataRoots() == nil {
			t.Fatal("allowed overlap through an existing symlink")
		}
	}
}
