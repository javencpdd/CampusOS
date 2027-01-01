package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestArchiveNormalizesTimeAndModes(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "runtime")
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := write(root, "bin/server", []byte("stub")); err != nil {
		t.Fatal(err)
	}
	if err := write(root, "release.json", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	one, two := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	if err := archive(root, one, "campusos"); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(root, "release.json"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filepath.Join(root, "bin/server"), time.Unix(1, 0), time.Unix(200, 0)); err != nil {
		t.Fatal(err)
	}
	if err := archive(root, two, "campusos"); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(one)
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(two)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("archive changed", err)
	}
	r, err := gzip.NewReader(bytes.NewReader(first))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	reader := tar.NewReader(r)
	for _, mode := range []int64{0755, 0644} {
		header, err := reader.Next()
		if err != nil || header.Mode != mode || header.ModTime.Unix() != 0 || header.Uid != 0 || header.Gid != 0 {
			t.Fatal(header, err)
		}
	}
}

func TestDistributionVerification(t *testing.T) {
	for _, what := range []string{"archive", "manifest", "runtime", "injected", "outer", "mode", "pinned"} {
		t.Run(what, func(t *testing.T) {
			dir := t.TempDir()
			live := filepath.Join(dir, "runtime")
			if err := os.MkdirAll(filepath.Join(live, "bin"), 0755); err != nil {
				t.Fatal(err)
			}
			exe := filepath.Join(live, "bin", "server")
			put := func(path string) {
				t.Helper()
				if err := os.WriteFile(path, []byte("demo"), 0755); err != nil {
					t.Fatal(err)
				}
			}
			put(exe)
			put(filepath.Join(dir, sourceTar))
			put(filepath.Join(dir, runtimeTar))
			if _, err := checksums(live, inner, []string{"bin/server"}); err != nil {
				t.Fatal(err)
			}
			want, err := checksums(dir, outer, []string{"runtime/" + inner, sourceTar, runtimeTar})
			if err != nil {
				t.Fatal(err)
			}
			if err := verify(dir, want); err != nil {
				t.Fatal(err)
			}
			target := ""
			switch what {
			case "archive":
				target = filepath.Join(dir, sourceTar)
			case "manifest":
				target = filepath.Join(live, inner)
			case "runtime":
				target = exe
			case "injected":
				target = filepath.Join(live, "local.conf")
			case "outer":
				target = filepath.Join(dir, outer)
			case "mode":
				if err := os.Chmod(exe, 0644); err != nil {
					t.Fatal(err)
				}
			case "pinned":
				want = "wrong"
			}
			if target != "" {
				if err := os.WriteFile(target, []byte("drift"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if err := verify(dir, want); err == nil {
				t.Fatal("undetected change")
			}
		})
	}
}
