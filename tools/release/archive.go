package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	sourceTar  = "source.tar.gz"
	runtimeTar = "campusos-linux-amd64.tar.gz"
	outer      = "SHA256SUMS"
	inner      = "MANIFEST.sha256"
)

// Normalize times, IDs and permission bits. Do not package parent directories,
// hard links, user state, local paths or output from earlier builds.
func archive(root, dst, prefix string) (err error) {
	names, err := inventory(root)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return errors.New("empty archive")
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	gz := gzip.NewWriter(out)
	tw := tar.NewWriter(gz)
	defer func() { err = errors.Join(err, tw.Close(), gz.Close(), out.Close()) }()
	for _, name := range names {
		if err = tarFile(tw, root, prefix, name); err != nil {
			return err
		}
	}
	return nil
}

func tarFile(tw *tar.Writer, root, prefix, name string) error {
	f, err := regular(root, name)
	if err != nil {
		return err
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		return err
	}
	mode := int64(0644)
	if prefix == "campusos" && strings.HasPrefix(name, "bin/") {
		mode = 0755
	}
	h := &tar.Header{Name: path.Join(prefix, name), Size: stat.Size(), Mode: mode, ModTime: time.Unix(0, 0), Typeflag: tar.TypeReg, Format: tar.FormatPAX}
	if err = tw.WriteHeader(h); err != nil {
		return err
	}
	_, err = io.Copy(tw, f)
	return err
}

func sums(root string, names []string) ([]byte, error) {
	entries, err := catalog(root, names)
	if err != nil {
		return nil, err
	}
	var result bytes.Buffer
	for _, e := range entries {
		fmt.Fprintf(&result, "%s  %s\n", e.SHA256, e.Path)
	}
	return result.Bytes(), nil
}

func checksums(root, name string, names []string) (string, error) {
	data, err := sums(root, names)
	if err != nil {
		return "", err
	}
	return digest(data), write(root, name, data)
}

// The outer digest is stored separately. Recompute the entire file list,
// including undeclared extras, instead of trusting paths read from the bundle.
func verify(root, expected string) error {
	names, err := inventory(root)
	if err != nil {
		return err
	}
	var top, runtime []string
	for _, name := range names {
		if sub, ok := strings.CutPrefix(name, "runtime/"); ok {
			if sub != inner {
				runtime = append(runtime, sub)
			}
		} else {
			top = append(top, name)
		}
	}
	if !slices.Equal(top, []string{outer, runtimeTar, sourceTar}) {
		return errors.New("unexpected release layout")
	}
	data, err := sums(root, []string{runtimeTar, sourceTar, "runtime/" + inner})
	if err != nil {
		return err
	}
	if expected == "" || digest(data) != expected {
		return errors.New("distribution checksum mismatch")
	}
	if saved, err := os.ReadFile(filepath.Join(root, outer)); err != nil || !bytes.Equal(saved, data) {
		return errors.New("invalid distribution manifest")
	}
	live := filepath.Join(root, "runtime")
	data, err = sums(live, runtime)
	if err != nil {
		return err
	}
	if saved, err := os.ReadFile(filepath.Join(live, inner)); err != nil || !bytes.Equal(saved, data) {
		return errors.New("runtime contents differ from the distribution")
	}
	for _, name := range runtime {
		stat, err := os.Stat(filepath.Join(live, name))
		if err != nil {
			return err
		}
		if (stat.Mode()&0111 != 0) != strings.HasPrefix(name, "bin/") {
			return fmt.Errorf("unexpected runtime permissions for %s", name)
		}
	}
	return nil
}
