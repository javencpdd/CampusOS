package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/campusos/CampusOS/sdk/theme"
)

// Bound directory enumeration as well as individual reads. A project
// may have four named JSON files and a single directory with two PNGs.
func readProject(name string) (theme.Pack, error) {
	root, err := os.OpenRoot(name)
	if err != nil {
		return theme.Pack{}, err
	}
	defer root.Close()
	parts := map[string][]byte{}
	for _, directory := range []string{".", "images"} {
		info, err := root.Lstat(directory)
		if directory == "images" && errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return theme.Pack{}, err
		}
		if !info.IsDir() {
			return theme.Pack{}, fmt.Errorf("%s must be a directory, not a link", directory)
		}
		dir, err := root.Open(directory)
		if err != nil {
			return theme.Pack{}, err
		}
		entries, err := dir.ReadDir(7)
		dir.Close()
		if err != nil && err != io.EOF {
			return theme.Pack{}, err
		}
		for _, entry := range entries {
			filename := path.Join(directory, entry.Name())
			if filename == "images" && entry.IsDir() {
				continue
			}
			limit := theme.SourceLimit(filename)
			if limit == 0 {
				return theme.Pack{}, fmt.Errorf("unrecognized project file %q", filename)
			}
			raw, err := readRegular(root, filepath.FromSlash(filename), limit)
			if err != nil {
				return theme.Pack{}, err
			}
			parts[filename] = raw
		}
	}
	return theme.Assemble(parts)
}

func readRegular(root *os.Root, name string, max int) ([]byte, error) {
	stat, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !stat.Mode().IsRegular() || stat.Size() > int64(max) {
		return nil, fmt.Errorf("%s: expected regular file up to %d bytes", name, max)
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	current, err := file.Stat()
	if err != nil || !os.SameFile(stat, current) {
		return nil, fmt.Errorf("%s changed during read", name)
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(max)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > max {
		return nil, fmt.Errorf("%s: more than %d bytes", name, max)
	}
	return data, nil
}

func load(command, name string) (theme.Pack, error) {
	name = filepath.Clean(name)
	info, err := os.Lstat(name)
	if err != nil {
		return theme.Pack{}, err
	}
	if info.IsDir() {
		if command == "unpack" {
			return theme.Pack{}, fmt.Errorf("unpack requires a single JSON file")
		}
		return readProject(name)
	}
	if command == "build" {
		return theme.Pack{}, fmt.Errorf("build requires a project directory")
	}
	if !info.Mode().IsRegular() {
		return theme.Pack{}, fmt.Errorf("expected a regular file or directory")
	}
	root, err := os.OpenRoot(filepath.Dir(name))
	if err != nil {
		return theme.Pack{}, err
	}
	defer root.Close()
	data, err := readRegular(root, filepath.Base(name), theme.MaxBytes)
	if err != nil {
		return theme.Pack{}, err
	}
	return theme.Parse(data)
}

func save(root *os.Root, name string, data []byte) error {
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, werr := file.Write(data)
	if err = errors.Join(werr, file.Close()); err != nil {
		_ = root.Remove(name)
	}
	return err
}

func saveDocument(name string, data []byte) error {
	root, err := os.OpenRoot(filepath.Dir(name))
	if err != nil {
		return err
	}
	defer root.Close()
	return save(root, filepath.Base(name), data)
}

func saveProject(name string, p theme.Pack) (err error) {
	parts, err := theme.Sources(p)
	if err != nil {
		return err
	}
	if err = os.Mkdir(name, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(name)
	if err != nil {
		return err
	}
	defer root.Close()
	var written []string
	defer func() {
		if err == nil {
			return
		}
		for _, file := range written {
			_ = root.Remove(file)
		}
		_ = root.Remove("images")
		_ = os.Remove(name)
	}()
	if err = root.Mkdir("images", 0700); err != nil {
		return err
	}
	for _, part := range slices.Sorted(maps.Keys(parts)) {
		file := filepath.FromSlash(part)
		if err = save(root, file, parts[part]); err != nil {
			return err
		}
		written = append(written, file)
	}
	return nil
}
