package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Never add generated documents to their own closed source directory,
// including when the chosen output parent is an alias of that directory.
func separateOutput(input, output string) error {
	info, err := os.Lstat(input)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return nil
	}
	canonical := func(name string) (string, error) {
		full, err := filepath.Abs(name)
		if err != nil {
			return "", err
		}
		return filepath.EvalSymlinks(full)
	}
	project, err := canonical(input)
	if err != nil {
		return err
	}
	parent, err := canonical(filepath.Dir(output))
	if err != nil {
		return err
	}
	if filepath.VolumeName(project) != filepath.VolumeName(parent) {
		return nil
	}
	rel, err := filepath.Rel(project, parent)
	if err != nil {
		return err
	}
	if rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return errors.New("输出路径必须位于源目录之外")
	}
	return nil
}
