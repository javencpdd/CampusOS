package snapshot

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"

	"github.com/google/uuid"
)

// Seal writes the only completeness marker after the database and original
// file trees have been flushed. Keep its digest outside this directory.
func Seal(ctx context.Context, root *os.Root, m Manifest) (string, error) {
	if err := m.Validate(); err != nil {
		return "", err
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil || len(raw) >= MaxManifest {
		return "", ErrInvalid
	}
	raw = append(raw, '\n')
	_, checksum, err := capture(ctx, root, manifestName, func(w io.Writer) error { _, err := w.Write(raw); return err })
	if err != nil {
		return "", err
	}
	return checksum, Sync(root)
}

func Header(root *os.Root, want string) (Manifest, error) {
	if !digest.MatchString(want) {
		return Manifest{}, ErrInvalid
	}
	file, err := readFile(root, manifestName, MaxManifest)
	if err != nil {
		return Manifest{}, err
	}
	raw, err := io.ReadAll(io.LimitReader(file, MaxManifest+1))
	file.Close()
	if err != nil || sum(raw) != want {
		return Manifest{}, ErrInvalid
	}
	var m Manifest
	if json.Unmarshal(raw, &m) != nil {
		return Manifest{}, ErrInvalid
	}
	canonical, err := json.MarshalIndent(m, "", "  ")
	if err != nil || !bytes.Equal(raw, append(canonical, '\n')) {
		return Manifest{}, ErrInvalid
	}
	if err := m.Validate(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func Verify(ctx context.Context, root *os.Root, want string) (Manifest, error) {
	m, err := Header(root, want)
	if err != nil {
		return Manifest{}, err
	}
	top := []string{manifestName, "database"}
	if m.Files.Volume != uuid.Nil {
		top = append(top, "objects")
	}
	if err = exactFiles(root, top...); err != nil {
		return Manifest{}, err
	}
	source, err := subdir(root, "database", false)
	if err != nil {
		return Manifest{}, err
	}
	defer source.Close()
	names := make([]string, len(m.Tables))
	for i, t := range m.Tables {
		names[i] = t.Name + ".copy"
	}
	if err = exactFiles(source, names...); err != nil {
		return Manifest{}, err
	}
	for i, t := range m.Tables {
		f, err := readFile(source, names[i], t.Bytes)
		if err != nil {
			return Manifest{}, err
		}
		var lines int64
		size, checksum, err := capture(ctx, nil, names[i], func(w io.Writer) error {
			buf := make([]byte, 64<<10)
			for {
				n, err := f.Read(buf)
				lines += int64(bytes.Count(buf[:n], []byte{'\n'}))
				if _, e := w.Write(buf[:n]); e != nil {
					return e
				}
				if err == io.EOF {
					return nil
				}
				if err != nil {
					return err
				}
			}
		})
		f.Close()
		if err != nil {
			return Manifest{}, err
		}
		if size != t.Bytes || lines != t.Rows || checksum != t.SHA256 {
			return Manifest{}, ErrInvalid
		}
	}
	if err = CopyOriginals(ctx, root, nil, m.Files); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func CopyOriginals(ctx context.Context, root, target *os.Root, want Inventory) error {
	if want.Volume == uuid.Nil {
		return nil
	}
	objects, err := subdir(root, "objects", false)
	if err != nil {
		return err
	}
	defer objects.Close()
	got, err := Transfer(ctx, objects, target)
	if err != nil {
		return err
	}
	if want != got {
		return ErrInvalid
	}
	return nil
}
