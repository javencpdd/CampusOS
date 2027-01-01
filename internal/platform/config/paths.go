package config

import (
	"errors"
	"io/fs"
	"path/filepath"
)

// Resolve existing ancestors even when the private volume is still empty.
func resolved(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	suffix := ""
	for {
		real, err := filepath.EvalSymlinks(absolute)
		if err == nil {
			return filepath.Join(real, suffix), nil
		}
		if !errors.Is(err, fs.ErrNotExist) || filepath.Dir(absolute) == absolute {
			return "", err
		}
		suffix = filepath.Join(filepath.Base(absolute), suffix)
		absolute = filepath.Dir(absolute)
	}
}

func inside(path, base string) bool {
	rel, err := filepath.Rel(base, path)
	return err == nil && filepath.IsLocal(rel)
}

// Separate checks both directions after resolving existing ancestors.
func Separate(a, b string) bool {
	x, err := resolved(a)
	if err != nil {
		return false
	}
	y, err := resolved(b)
	return err == nil && !inside(x, y) && !inside(y, x)
}

func (c Config) dataRoots() error {
	data, err := resolved(c.DataDir)
	if err != nil || !filepath.IsAbs(c.DataDir) || filepath.Dir(data) == data {
		return errors.New("CAMPUSOS_DATA_DIR must be a dedicated absolute directory")
	}
	for _, path := range []string{c.WebDist, c.AdminDist} {
		if path == "" {
			continue
		}
		if !Separate(data, path) {
			return errors.New("CAMPUSOS_DATA_DIR must be separate from web and admin roots")
		}
	}
	return nil
}
