package snapshot

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/campusos/CampusOS/internal/platform/config"
)

const manifestName = "manifest.json"

var (
	ErrPath    = errors.New("snapshot and data require separate, private directories")
	ErrExists  = errors.New("destination already exists")
	ErrStorage = errors.New("snapshot storage operation failed")
)

// Require a dedicated directory outside private storage and all served
// directories. Never follow an alternate path supplied in a manifest.
func Separate(dir string, other ...string) error {
	if !filepath.IsAbs(dir) || dir != filepath.Clean(dir) || filepath.Dir(dir) == dir {
		return ErrPath
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(dir))
	if err != nil || parent != filepath.Dir(dir) {
		return ErrPath
	}
	for _, path := range other {
		if path == "" {
			continue
		}
		if !config.Separate(dir, path) {
			return ErrPath
		}
	}
	return nil
}

func private(info fs.FileInfo) bool {
	return runtime.GOOS == "windows" || info.Mode().Perm()&0077 == 0
}

func OpenRoot(path string) (*os.Root, error) {
	real, err := filepath.EvalSymlinks(path)
	if err != nil || real != path || !filepath.IsAbs(path) {
		return nil, ErrPath
	}
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || !private(info) {
		return nil, ErrPath
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, ErrPath
	}
	return root, nil
}

func subdir(r *os.Root, name string, create bool) (*os.Root, error) {
	if create {
		if err := r.Mkdir(name, 0700); err != nil {
			return nil, ErrStorage
		}
	}
	info, err := r.Lstat(name)
	if err != nil || !info.IsDir() || !private(info) {
		return nil, ErrPath
	}
	return r.OpenRoot(name)
}

func Sync(r *os.Root) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	dir, err := r.Open(".")
	if err != nil {
		return ErrStorage
	}
	return errors.Join(dir.Sync(), dir.Close())
}

func readFile(root *os.Root, name string, limit int64) (*os.File, error) {
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || !private(info) || info.Size() > limit {
		return nil, ErrInvalid
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, ErrStorage
	}
	current, err := f.Stat()
	if err != nil || !os.SameFile(info, current) || !current.Mode().IsRegular() {
		f.Close()
		return nil, ErrInvalid
	}
	return f, nil
}

type stream struct {
	ctx    context.Context
	writer io.Writer
	total  int64
}

func (s *stream) Write(p []byte) (int, error) {
	if err := s.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := s.writer.Write(p)
	s.total += int64(n)
	return n, err
}

// A nil target performs the same bounded streaming digest without writing.
func capture(ctx context.Context, target *os.Root, name string, send func(io.Writer) error) (int64, string, error) {
	h := sha256.New()
	w := &stream{ctx: ctx, writer: h}
	var file *os.File
	if target != nil {
		f, err := target.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return 0, "", ErrStorage
		}
		file = f
		w.writer = io.MultiWriter(f, h)
	}
	err := send(w)
	if file != nil {
		if err == nil {
			err = file.Sync()
		}
		err = errors.Join(err, file.Close())
	}
	if err != nil {
		return 0, "", err
	}
	return w.total, hex.EncodeToString(h.Sum(nil)), nil
}

func exactFiles(dir *os.Root, names ...string) error {
	entries, err := fs.ReadDir(dir.FS(), ".")
	if err != nil || len(entries) != len(names) {
		return ErrInvalid
	}
	expected := make(map[string]bool, len(names))
	for _, name := range names {
		expected[name] = true
	}
	for _, item := range entries {
		if !expected[item.Name()] || item.Type()&fs.ModeSymlink != 0 {
			return ErrInvalid
		}
	}
	return nil
}

func sum(raw []byte) string { return fmt.Sprintf("%x", sha256.Sum256(raw)) }
