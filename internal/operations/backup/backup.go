// Package backup exports a verified, private snapshot of a stopped instance.
package backup

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/operations/internal/snapshot"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Manifest = snapshot.Manifest
type Inspect = snapshot.Inspect

var (
	ErrInvalid = snapshot.ErrInvalid
	ErrVersion = snapshot.ErrVersion
	ErrStorage = snapshot.ErrStorage
	ErrObjects = snapshot.ErrObjects
	ErrExists  = snapshot.ErrExists
	ErrPath    = snapshot.ErrPath
)

type Report struct {
	Manifest Manifest
	Digest   string
}

func Verify(ctx context.Context, path, want string) (Report, error) {
	root, err := snapshot.OpenRoot(path)
	if err != nil {
		return Report{}, err
	}
	defer root.Close()
	m, err := snapshot.Verify(ctx, root, want)
	if err != nil {
		return Report{}, err
	}
	return Report{Manifest: m, Digest: want}, nil
}

func Create(ctx context.Context, cfg config.Config, path string, inspect Inspect) (Report, error) {
	if err := snapshot.Separate(path, cfg.DataDir, cfg.AdminDist, cfg.WebDist); err != nil {
		return Report{}, err
	}
	if err := os.Mkdir(path, 0700); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return Report{}, ErrExists
		}
		return Report{}, ErrStorage
	}
	created, err := os.Lstat(path)
	if err != nil {
		return Report{}, ErrStorage
	}
	success := false
	defer func() {
		// Only remove this invocation's incomplete output, never an existing
		// backup or a directory that has since replaced this one.
		if !success {
			if now, err := os.Lstat(path); err == nil && os.SameFile(created, now) {
				_ = os.RemoveAll(path)
			}
		}
	}()
	root, err := snapshot.OpenRoot(path)
	if err != nil {
		return Report{}, err
	}
	defer root.Close()
	var report Report
	err = db.Offline(ctx, cfg, func(txctx context.Context, d *db.Database, tx pgx.Tx) error {
		status, err := bootstrap.Survey(txctx, tx)
		if err != nil {
			return err
		}
		if err = status.Instance.Active(); err != nil {
			return err
		}
		files, err := snapshot.Originals(txctx, d, cfg.DataDir, inspect, root)
		if err != nil {
			return err
		}
		if cfg.DataDir != "" {
			check, err := inspect(txctx, d, path)
			if err != nil || !check.Clean() || check.Examined != files.Count {
				return ErrObjects
			}
		}
		m, err := snapshot.Export(txctx, tx, cfg, status, root)
		if err != nil {
			return err
		}
		m.Files = files
		report.Manifest = m
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	if report.Digest, err = snapshot.Seal(ctx, root, report.Manifest); err != nil {
		return Report{}, err
	}
	if _, err = snapshot.Verify(ctx, root, report.Digest); err != nil {
		return Report{}, err
	}
	parent, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return Report{}, ErrStorage
	}
	defer parent.Close()
	if err = snapshot.Sync(parent); err != nil {
		return Report{}, ErrStorage
	}
	success = true
	return report, nil
}
