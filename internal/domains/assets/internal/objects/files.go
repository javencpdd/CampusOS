package objects

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
)

type interruptible struct {
	ctx context.Context
	src io.Reader
}

func (in interruptible) Read(p []byte) (int, error) {
	if err := in.ctx.Err(); err != nil {
		return 0, err
	}
	return in.src.Read(p)
}

func Hash(ctx context.Context, in io.Reader, expected int64, out io.Writer) (string, error) {
	if expected < 1 || expected > api.MaxSize || in == nil {
		return "", api.ErrInvalid
	}
	h := sha256.New()
	writer := io.Writer(h)
	if out != nil {
		writer = io.MultiWriter(out, h)
	}
	n, err := io.Copy(writer, io.LimitReader(interruptible{ctx, in}, expected+1))
	if err != nil {
		return "", err
	}
	if n != expected {
		return "", api.ErrInvalid
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func shard(root *os.Root, name string, create bool) error {
	if create {
		err := root.Mkdir(name, 0700)
		if err == nil {
			if err = syncDir(root, "."); err != nil {
				return err
			}
		} else if !errors.Is(err, fs.ErrExist) {
			return err
		}
	}
	info, err := root.Lstat(name)
	if err != nil {
		return err
	}
	if !info.IsDir() || !private(info) {
		return api.ErrUnavailable
	}
	return nil
}

func (v *Volume) Stage(ctx context.Context, o domain.Object, in io.Reader) (string, error) {
	root, err := v.open()
	if err != nil {
		return "", err
	}
	defer root.Close()
	dir, temp, _ := location(o.ID)
	if err = shard(root, dir, true); err != nil {
		return "", err
	}
	f, err := root.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		return "", err
	}
	defer f.Close()
	digest, err := Hash(ctx, in, o.Size, f)
	if err != nil {
		return "", err
	}
	if o.Expected != "" && digest != o.Expected {
		return "", api.ErrInvalid
	}
	if err = f.Sync(); err != nil {
		return "", err
	}
	if err = domain.ValidateContent(f, o.MediaType, o.Size); err != nil {
		return "", err
	}
	// Verify the stored bytes independently of the incoming stream.
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	actual, err := Hash(ctx, f, o.Size, nil)
	if err != nil {
		return "", err
	}
	if actual != digest {
		return "", api.ErrUnavailable
	}
	return digest, nil
}

// Seal is called under the live writer's row lock. A hard link makes the
// immutable name visible atomically and fails if the destination exists.
func (v *Volume) Seal(id uuid.UUID) error {
	root, err := v.open()
	if err != nil {
		return err
	}
	defer root.Close()
	dir, temp, final := location(id)
	if err = shard(root, dir, false); err != nil {
		return err
	}
	info, err := root.Lstat(temp)
	if err != nil || !info.Mode().IsRegular() || !private(info) {
		return api.ErrUnavailable
	}
	if err = root.Link(temp, final); err != nil {
		return err
	}
	if err = root.Remove(temp); err != nil {
		return err
	}
	return syncDir(root, dir)
}

func (v *Volume) Read(ctx context.Context, o domain.Object) (api.Opened, error) {
	root, err := v.open()
	if err != nil {
		return api.Opened{}, err
	}
	defer root.Close()
	dir, _, final := location(o.ID)
	if err = shard(root, dir, false); err != nil {
		return api.Opened{}, api.ErrUnavailable
	}
	info, err := root.Lstat(final)
	if err != nil || !info.Mode().IsRegular() || !private(info) || info.Size() != o.Size {
		return api.Opened{}, api.ErrUnavailable
	}
	f, err := root.Open(final)
	if err != nil {
		return api.Opened{}, api.ErrUnavailable
	}
	actual, err := Hash(ctx, f, o.Size, nil)
	if err != nil || actual != o.Digest {
		f.Close()
		return api.Opened{}, api.ErrUnavailable
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		f.Close()
		return api.Opened{}, api.ErrUnavailable
	}
	return api.Opened{Metadata: o.Metadata, File: f}, nil
}

// Remove is idempotent and only acts on an explicitly authorized object.
// The database owner first freezes the object against restore and new links.
func (v *Volume) Remove(id uuid.UUID) error {
	root, err := v.open()
	if err != nil {
		return err
	}
	defer root.Close()
	dir, temp, final := location(id)
	if err = shard(root, dir, false); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	for _, name := range []string{temp, final} {
		if err = root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return syncDir(root, dir)
}

func (v *Volume) Match(ctx context.Context, o domain.Object, in io.Reader) error {
	digest, err := Hash(ctx, in, o.Size, nil)
	if err != nil {
		return err
	}
	if digest != o.Digest {
		return api.ErrConflict
	}
	return nil
}
