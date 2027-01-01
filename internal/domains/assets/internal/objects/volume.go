// Package objects is the filesystem adapter for private originals.
// All names below the data root are generated locally from UUIDs.
package objects

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
)

const marker = ".volume-id"

type Volume struct {
	path string
	id   uuid.UUID
}

func private(info fs.FileInfo) bool {
	return runtime.GOOS == "windows" || info.Mode().Perm()&0077 == 0
}

func syncDir(root *os.Root, name string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	dir, err := root.Open(name)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

// Connect allows creation of a marker only in an empty directory when
// the database has never allocated an object. Missing storage must never
// be mistaken for a new instance.
func Connect(dir string, id uuid.UUID, fresh bool) (*Volume, error) {
	if !filepath.IsAbs(dir) || id == uuid.Nil {
		return nil, api.ErrUnavailable
	}
	path := filepath.Join(dir, "objects")
	if fresh {
		if err := os.MkdirAll(path, 0700); err != nil {
			return nil, err
		}
	}
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || !private(info) {
		return nil, api.ErrUnavailable
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if _, err = root.Lstat(marker); errors.Is(err, fs.ErrNotExist) && fresh {
		dir, err := root.Open(".")
		if err != nil {
			return nil, err
		}
		_, err = dir.Readdirnames(1)
		dir.Close()
		if err != io.EOF {
			return nil, api.ErrUnavailable
		}
		f, err := root.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return nil, err
		}
		_, err = f.WriteString(id.String() + "\n")
		if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
			return nil, err
		}
		if err = syncDir(root, "."); err != nil {
			return nil, err
		}
	}
	volume := &Volume{path: path, id: id}
	if !volume.matches(root) {
		return nil, api.ErrUnavailable
	}
	return volume, nil
}

func (v *Volume) matches(root *os.Root) bool {
	info, err := root.Lstat(marker)
	if err != nil || !private(info) || !info.Mode().IsRegular() || info.Size() != 37 {
		return false
	}
	raw, err := root.ReadFile(marker)
	return err == nil && bytes.Equal(raw, []byte(v.id.String()+"\n"))
}

func (v *Volume) open() (*os.Root, error) {
	if v == nil {
		return nil, api.ErrUnavailable
	}
	info, err := os.Lstat(v.path)
	if err != nil || !info.IsDir() || !private(info) {
		return nil, api.ErrUnavailable
	}
	root, err := os.OpenRoot(v.path)
	if err != nil {
		return nil, api.ErrUnavailable
	}
	if !v.matches(root) {
		root.Close()
		return nil, api.ErrUnavailable
	}
	return root, nil
}

func (v *Volume) Check() error {
	r, err := v.open()
	if err != nil {
		return err
	}
	return r.Close()
}

func location(id uuid.UUID) (dir, stage, final string) {
	key := id.String()
	return key[:2], key[:2] + "/" + key + ".part", key[:2] + "/" + key + ".bin"
}
