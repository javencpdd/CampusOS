package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type inputs struct {
	Format     int      `json:"format"`
	BaseCommit string   `json:"baseCommit"`
	Modified   bool     `json:"modifiedInputs"`
	Tools      versions `json:"tools"`
	Files      []entry  `json:"files"`
}

func (b builder) gitNames(root string, args ...string) ([]string, error) {
	raw, err := b.command(root, "git", args...).Output()
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00"), nil
}

func (b builder) checkout(root string) (inputs, error) {
	in := inputs{Format: 1}
	var err error
	if in.Tools, err = b.tools(root); err != nil {
		return in, err
	}
	top, err := b.output(root, "git", "rev-parse", "--show-toplevel")
	if err != nil || top != root {
		return in, errors.New("run from the repository root or specify --frozen")
	}
	if in.BaseCommit, err = b.output(root, "git", "rev-parse", "HEAD"); err != nil {
		return in, err
	}
	tracked, err := b.gitNames(root, "ls-files", "--cached", "-z")
	if err != nil {
		return in, err
	}
	extra, err := b.gitNames(root, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return in, err
	}
	changed, err := b.gitNames(root, "diff", "--name-only", "--no-renames", "-z", "HEAD")
	if err != nil {
		return in, err
	}
	visible, modified := map[string]bool{}, map[string]bool{}
	for _, name := range append(changed, extra...) {
		modified[name] = true
	}
	var paths []string
	for _, name := range append(tracked, extra...) {
		if name == "" {
			continue
		}
		visible[name] = true
		if sourcePath(name) {
			if _, err := os.Lstat(filepath.Join(root, name)); errors.Is(err, fs.ErrNotExist) {
				continue
			}
			paths = append(paths, name)
		}
	}
	if in.Files, err = b.selectFiles(root, paths); err != nil {
		return in, err
	}
	for _, file := range in.Files {
		if !visible[file.Path] {
			return in, fmt.Errorf("required but ignored by Git: %s", file.Path)
		}
		in.Modified = in.Modified || modified[file.Path]
	}
	return in, nil
}

// Rebuild without Git. The expected digest must come from the known source
// export, independently of any value provided in the extracted directory.
func (b builder) frozen(root, expected string) (inputs, error) {
	var in inputs
	names, err := inventory(root)
	if err != nil {
		return in, err
	}
	body, err := os.ReadFile(filepath.Join(root, inputsName))
	if err != nil || digest(body) != expected {
		return in, errors.New("source manifest checksum mismatch")
	}
	if err = json.Unmarshal(body, &in); err != nil || in.Format != 1 {
		return in, errors.New("unknown source manifest")
	}
	clean, err := canonical(in)
	if err != nil || !bytes.Equal(clean, body) {
		return in, errors.New("noncanonical source manifest")
	}
	if len(names) != len(in.Files)+1 {
		return in, errors.New("unexpected files in exported source")
	}
	got, err := catalog(root, slices.DeleteFunc(names, func(s string) bool { return s == inputsName }))
	if err != nil {
		return in, err
	}
	if !slices.Equal(got, in.Files) {
		return in, errors.New("exported source files have changed")
	}
	tools, err := b.tools(root)
	if err != nil {
		return in, err
	}
	if tools != in.Tools {
		return in, fmt.Errorf("rebuild requires original tools %+v", in.Tools)
	}
	return in, nil
}

func (b builder) export(root, work string, in inputs) (string, error) {
	if err := os.Mkdir(work, 0755); err != nil {
		return "", err
	}
	for _, e := range in.Files {
		if err := copyFile(root, e.Path, work, e.Path, 0644); err != nil {
			return "", err
		}
	}
	files, err := inventory(work)
	if err != nil {
		return "", err
	}
	got, err := b.selectFiles(work, files)
	if err != nil {
		return "", err
	}
	if len(files) != len(in.Files) || !slices.Equal(got, in.Files) {
		return "", errors.New("source drift or incomplete release dependency graph")
	}
	body, err := canonical(in)
	if err != nil {
		return "", err
	}
	return digest(body), write(work, inputsName, body)
}
