package restore

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/operations/internal/snapshot"
	"github.com/campusos/CampusOS/internal/platform/db"
)

var ErrDirectory = errors.New("restore requires a separate empty directory for originals or no data root for a text-only snapshot")

func restoreFiles(ctx context.Context, d *db.Database, source *os.Root, dir string, inv snapshot.Inventory, inspect snapshot.Inspect) error {
	if inspect == nil {
		return snapshot.ErrInvalid
	}
	if inv.Volume == uuid.Nil {
		if dir != "" {
			return ErrDirectory
		}
		report, err := inspect(ctx, d, "")
		if err != nil || !report.Clean() || report.Examined != 0 {
			return snapshot.ErrObjects
		}
		return nil
	}
	if dir == "" {
		return ErrDirectory
	}
	// This directory is provisioned by the operator and may be the root
	// of a named volume. Never initialize or empty a populated location.
	real, err := filepath.EvalSymlinks(dir)
	if err != nil || real != dir || !filepath.IsAbs(dir) {
		return ErrDirectory
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) > 0 {
		return ErrDirectory
	}
	temp, err := os.MkdirTemp(dir, ".restoring-")
	if err != nil {
		return ErrDirectory
	}
	defer os.RemoveAll(temp)
	staged, err := snapshot.OpenRoot(temp)
	if err != nil {
		return err
	}
	defer staged.Close()
	if err = snapshot.CopyOriginals(ctx, source, staged, inv); err != nil {
		return err
	}
	result, err := inspect(ctx, d, temp)
	if err != nil || !result.Clean() || result.Examined != inv.Count {
		return snapshot.ErrObjects
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	entries, err = os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != filepath.Base(temp) {
		return ErrDirectory
	}
	if err = os.Rename(filepath.Join(temp, "objects"), filepath.Join(dir, "objects")); err != nil {
		return ErrDirectory
	}
	// On an ambiguous commit failure keep this verified volume for
	// inspection. Never remove originals after they have been published.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return snapshot.ErrStorage
	}
	defer root.Close()
	return snapshot.Sync(root)
}
