package objects

import (
	"context"
	"errors"
	"io/fs"
	"strings"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
)

// Integrity returns separate missing and invalid results. Infrastructure
// failures stop the whole inspection instead of declaring a clean result.
func (v *Volume) Integrity(ctx context.Context, o domain.Object) (missing, corrupt bool, err error) {
	root, err := v.open()
	if err != nil {
		return false, false, err
	}
	defer root.Close()
	dir, _, path := location(o.ID)
	if err = shard(root, dir, false); errors.Is(err, fs.ErrNotExist) {
		return true, false, nil
	}
	if err != nil {
		return false, false, err
	}
	info, err := root.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return true, false, nil
	}
	if err != nil {
		return false, false, err
	}
	if !info.Mode().IsRegular() || info.Size() != o.Size || !private(info) {
		return false, true, nil
	}
	f, err := root.Open(path)
	if err != nil {
		return false, false, err
	}
	defer f.Close()
	sum, err := Hash(ctx, f, o.Size, nil)
	if err != nil {
		return false, false, err
	}
	return false, sum != o.Digest, nil
}

// Walk never follows a link or passes a pathname out of this adapter.
func (v *Volume) Walk(ctx context.Context, visit func([]domain.Stored) error) error {
	root, err := v.open()
	if err != nil {
		return err
	}
	defer root.Close()
	batch := make([]domain.Stored, 0, 128)
	err = fs.WalkDir(root.FS(), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if path == marker || path == "." {
			return nil
		}
		if entry.IsDir() && len(path) == 2 && strings.Trim(path, "0123456789abcdef") == "" {
			return nil
		}
		var item domain.Stored
		if entry.Type().IsRegular() {
			if id, err := uuid.Parse(strings.TrimSuffix(strings.TrimSuffix(entry.Name(), ".bin"), ".part")); err == nil {
				_, temp, final := location(id)
				if path == temp || path == final {
					item = domain.Stored{ID: id, Staged: path == temp}
				}
			}
		}
		batch = append(batch, item)
		if len(batch) == cap(batch) {
			if err = visit(batch); err != nil {
				return err
			}
			batch = batch[:0]
		}
		if entry.IsDir() {
			return fs.SkipDir
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(batch) > 0 {
		return visit(batch)
	}
	return nil
}
