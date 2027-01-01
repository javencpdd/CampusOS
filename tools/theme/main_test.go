package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/campusos/CampusOS/sdk/theme"
)

func must(t *testing.T, args ...string) {
	t.Helper()
	if err := run(args, io.Discard); err != nil {
		t.Fatal(args, err)
	}
}
func reject(t *testing.T, args ...string) {
	t.Helper()
	if err := run(args, io.Discard); err == nil {
		t.Fatal("accepted", args)
	}
}
func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func TestStandaloneRoundTrip(t *testing.T) {
	for _, target := range []string{theme.Web, theme.Admin, theme.Space} {
		t.Run(target, func(t *testing.T) {
			base := t.TempDir()
			src, doc, html := filepath.Join(base, "a"), filepath.Join(base, "style.json"), filepath.Join(base, "preview.html")
			must(t, "init", "-target", target, "-id", "club", "-out", src)
			must(t, "validate", "-in", src)
			must(t, "build", "-in", src, "-out", doc)
			before := read(t, doc)
			p, err := theme.Parse(before)
			if err != nil || p.Target != target || p.ID != "club" {
				t.Fatal(err, p)
			}
			must(t, "validate", "-in", doc)
			reject(t, "build", "-in", src, "-out", doc)
			reject(t, "unpack", "-in", doc, "-out", src)
			if !bytes.Equal(before, read(t, doc)) {
				t.Fatal("overwrote existing output")
			}
			copyDir := filepath.Join(base, "copy")
			must(t, "unpack", "-in", doc, "-out", copyDir)
			after := filepath.Join(base, "copy.json")
			must(t, "build", "-in", copyDir, "-out", after)
			if !bytes.Equal(before, read(t, after)) {
				t.Fatal("non-deterministic project")
			}
			must(t, "preview", "-in", src, "-out", html)
			page := string(read(t, html))
			if !strings.Contains(page, "default-src 'none'") || !strings.Contains(page, "data-document=") || strings.Contains(page, "ZgotmplZ") {
				t.Fatal("invalid HTML")
			}
			again := filepath.Join(base, "again.html")
			must(t, "preview", "-in", doc, "-out", again)
			if page != string(read(t, again)) {
				t.Fatal("non-deterministic preview")
			}
		})
	}
}
func TestStrictProjectBoundaries(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "src")
	must(t, "init", "-out", src)
	reject(t, "build", "-in", src, "-out", filepath.Join(src, "style.json"))
	reject(t, "preview", "-in", src, "-out", filepath.Join(src, "images", "proof.html"))
	reject(t, "init", "-id", "../escape", "-out", filepath.Join(base, "bad"))
	reject(t, "init", "-target", "everyone", "-out", filepath.Join(base, "bad"))
	reject(t, "init", "-out", src)
	reject(t, "validate", "-in", src, "--unknown")
	for _, file := range []string{"extra.json", "images/test.png", "images/logo.png", "images/artwork.png"} {
		name := filepath.Join(src, file)
		if err := os.WriteFile(name, []byte("not an image"), 0600); err != nil {
			t.Fatal(err)
		}
		reject(t, "validate", "-in", src)
		if err := os.Remove(name); err != nil {
			t.Fatal(err)
		}
	}
	f := filepath.Join(base, "large")
	if err := os.WriteFile(f, make([]byte, theme.MaxBytes+1), 0600); err != nil {
		t.Fatal(err)
	}
	reject(t, "validate", "-in", f)
	must(t, "validate", "-in", src)
}
func TestNoLinks(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "src")
	alias := filepath.Join(base, "alias")
	must(t, "init", "-out", dir)
	if err := os.Symlink(dir, alias); err != nil {
		t.Skip("symlinks unavailable")
	}
	reject(t, "validate", "-in", alias)
	reject(t, "build", "-in", dir, "-out", filepath.Join(alias, "style.json"))
	for _, part := range []string{"images", "tokens.json"} {
		src := filepath.Join(dir, part)
		dst := filepath.Join(base, part)
		if err := os.Rename(src, dst); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(dst, src); err != nil {
			t.Fatal(err)
		}
		reject(t, "validate", "-in", dir)
		if err := os.Remove(src); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(dst, src); err != nil {
			t.Fatal(err)
		}
	}
}
func TestNoExecutableMetadata(t *testing.T) {
	p := theme.New(theme.Web, "test")
	p.Description = `" onload="alert(1)&`
	data, err := theme.Encode(p)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := render(p, data)
	if err != nil || bytes.Contains(raw, []byte(p.Description)) {
		t.Fatal("raw metadata in page", err)
	}
	p.Description = "</script>"
	if _, err := theme.Encode(p); err == nil {
		t.Fatal("accepted markup")
	}
}
