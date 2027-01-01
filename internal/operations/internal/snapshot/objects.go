package snapshot

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

// Inspect is supplied by the assets owner at the CLI composition root.
// Run it against exactly the transaction whose data is being transferred.
type Inspect func(context.Context, *db.Database, string) (assets.Inspection, error)

var ErrObjects = errors.New("originals, pending operations, references or quotas do not match")

func Originals(ctx context.Context, d *db.Database, dir string, inspect Inspect, target *os.Root) (Inventory, error) {
	if inspect == nil || !d.InTransaction(ctx) {
		return Inventory{}, ErrInvalid
	}
	report, err := inspect(ctx, d, dir)
	if err != nil || !report.Clean() {
		return Inventory{}, ErrObjects
	}
	if dir == "" {
		if report.Examined != 0 {
			return Inventory{}, ErrObjects
		}
		return Inventory{}, nil
	}
	base, err := filepath.EvalSymlinks(dir)
	if err != nil || base != dir {
		return Inventory{}, ErrPath
	}
	input, err := OpenRoot(filepath.Join(dir, "objects"))
	if err != nil {
		return Inventory{}, err
	}
	defer input.Close()
	inv, err := Transfer(ctx, input, target)
	if err != nil {
		return Inventory{}, err
	}
	if inv.Count != report.Examined {
		return Inventory{}, ErrObjects
	}
	return inv, nil
}

func Transfer(ctx context.Context, objects, target *os.Root) (Inventory, error) {
	var inv Inventory
	var dest *os.Root
	if target != nil {
		var err error
		dest, err = subdir(target, "objects", true)
		if err != nil {
			return inv, err
		}
		defer dest.Close()
	}
	marker, err := readFile(objects, ".volume-id", 37)
	if err != nil {
		return inv, err
	}
	raw, err := io.ReadAll(io.LimitReader(marker, 38))
	marker.Close()
	if err != nil || len(raw) != 37 {
		return inv, ErrInvalid
	}
	inv.Volume, err = uuid.Parse(string(raw[:36]))
	if err != nil || inv.Volume == uuid.Nil || string(raw) != inv.Volume.String()+"\n" {
		return inv, ErrInvalid
	}
	if _, _, err = capture(ctx, dest, ".volume-id", func(w io.Writer) error { _, err := w.Write(raw); return err }); err != nil {
		return inv, err
	}
	h := sha256.New()
	h.Write(raw)
	shards, err := fs.ReadDir(objects.FS(), ".")
	if err != nil {
		return inv, err
	}
	for _, entry := range shards {
		dir := entry.Name()
		if dir == ".volume-id" {
			continue
		}
		if !entry.IsDir() || len(dir) != 2 || strings.Trim(dir, "0123456789abcdef") != "" {
			return inv, ErrInvalid
		}
		if err = copyShard(ctx, objects, dest, dir, &inv, h); err != nil {
			return inv, err
		}
	}
	inv.SHA256 = fmt.Sprintf("%x", h.Sum(nil))
	if dest != nil {
		err = Sync(dest)
	}
	return inv, err
}

func copyShard(ctx context.Context, objects, dest *os.Root, dir string, inv *Inventory, h io.Writer) error {
	source, err := subdir(objects, dir, false)
	if err != nil {
		return err
	}
	defer source.Close()
	var to *os.Root
	if dest != nil {
		to, err = subdir(dest, dir, true)
		if err != nil {
			return err
		}
		defer to.Close()
	}
	items, err := fs.ReadDir(source.FS(), ".")
	if err != nil {
		return err
	}
	// Directory names also enter the digest, so an untracked empty
	// directory cannot be added or removed from a validated snapshot.
	fmt.Fprintln(h, dir)
	for _, entry := range items {
		name := entry.Name()
		id, err := uuid.Parse(strings.TrimSuffix(name, ".bin"))
		if err != nil || id == uuid.Nil || name != id.String()+".bin" || name[:2] != dir {
			return ErrInvalid
		}
		f, err := readFile(source, name, assets.MaxSize)
		if err != nil {
			return err
		}
		size, checksum, err := capture(ctx, to, name, func(w io.Writer) error {
			_, err := io.Copy(w, io.LimitReader(f, assets.MaxSize+1))
			return err
		})
		f.Close()
		if err != nil {
			return err
		}
		if size < 1 || size > assets.MaxSize {
			return ErrInvalid
		}
		fmt.Fprintf(h, "%s %d %s\n", name, size, checksum)
		inv.Bytes += size
		inv.Count++
	}
	if to != nil {
		return Sync(to)
	}
	return nil
}
