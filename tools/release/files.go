package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type entry struct {
	Path   string `json:"path"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

func digest(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

var filename = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_+./-]*$`)

func valid(name string) bool {
	if !filename.MatchString(name) || !fs.ValidPath(name) {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, ".") || part == "node_modules" {
			return false
		}
	}
	return true
}

// Check every component even when a link would stay inside the checkout.
// Build inputs must be ordinary files that can be reproduced in a clean tree.
func regular(root, name string) (*os.File, error) {
	if !valid(name) {
		return nil, fmt.Errorf("unsafe release path %q", name)
	}
	full := root
	parts := strings.Split(name, "/")
	for i, part := range parts {
		full = filepath.Join(full, part)
		info, err := os.Lstat(full)
		if err != nil {
			return nil, err
		}
		if i < len(parts)-1 && !info.IsDir() || i == len(parts)-1 && !info.Mode().IsRegular() {
			return nil, fmt.Errorf("unexpected file type for %s", name)
		}
	}
	return os.OpenInRoot(root, name)
}

func describe(root, name string) (entry, error) {
	f, err := regular(root, name)
	if err != nil {
		return entry{}, err
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	return entry{name, size, hex.EncodeToString(h.Sum(nil))}, err
}

func catalog(root string, names []string) ([]entry, error) {
	names = slices.Clone(names)
	slices.Sort(names)
	files := make([]entry, 0, len(names))
	for _, name := range slices.Compact(names) {
		e, err := describe(root, name)
		if err != nil {
			return nil, err
		}
		files = append(files, e)
	}
	return files, nil
}

func inventory(root string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(name string, info fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !valid(rel) || !info.Type().IsRegular() {
			return fmt.Errorf("unsupported release entry %s", rel)
		}
		paths = append(paths, rel)
		return nil
	})
	slices.Sort(paths)
	return paths, err
}

func copyFile(from, src, to, dst string, mode fs.FileMode) error {
	f, err := regular(from, src)
	if err != nil {
		return err
	}
	defer f.Close()
	if !valid(dst) {
		return fmt.Errorf("invalid destination %s", dst)
	}
	name := filepath.Join(to, dst)
	if err = os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		return err
	}
	out, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, f)
	return errors.Join(err, out.Chmod(mode), out.Close())
}

func canonical(value any) ([]byte, error) {
	b, err := json.MarshalIndent(value, "", "  ")
	return append(b, '\n'), err
}

func write(root, name string, b []byte) error {
	if !valid(name) {
		return errors.New("invalid metadata path")
	}
	f, err := os.OpenFile(filepath.Join(root, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	return errors.Join(err, f.Close())
}
