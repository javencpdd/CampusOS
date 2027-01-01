package server

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestEncodingPreferences(t *testing.T) {
	for _, tc := range []struct {
		values []string
		accept bool
	}{
		{nil, false}, {[]string{"br, deflate"}, false}, {[]string{"GZip"}, true},
		{[]string{"br, gzip; q=0.5"}, true}, {[]string{"*"}, true},
		{[]string{"gzip;q=0", "*;q=1"}, false}, {[]string{"*;q=0, gzip"}, true},
		{[]string{"identity;q=1,gzip;q=0.3"}, false}, {[]string{"identity;q=0.1, gzip;q=0.5"}, true},
		{[]string{"gzip;q=NaN"}, false}, {[]string{"gzip;q=3"}, false},
		{[]string{"gzip;q=x,*"}, false}, {[]string{"gzip;q="}, false},
	} {
		if got := prefersGzip(http.Header{"Accept-Encoding": tc.values}); got != tc.accept {
			t.Errorf("Accept-Encoding %q: %v", tc.values, got)
		}
	}
}

func TestStaticCompression(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name string, body []byte) string {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.WriteFile(file, body, 0600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	raw := bytes.Repeat([]byte("/* component */\n"), 200)
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index.html", "assets/main.js", "assets/main.css", "assets/old.js", "assets/icon.svg"} {
		write(name, raw)
		gz := write(name+".gz", buf.Bytes())
		if name == "assets/old.js" {
			old := time.Now().Add(-time.Hour)
			if err := os.Chtimes(gz, old, old); err != nil {
				t.Fatal(err)
			}
		}
	}
	write("assets/missing.js", raw)
	handler, err := Web(root)
	if err != nil {
		t.Fatal(err)
	}
	serve := func(method, path, encoding, part string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if encoding != "" {
			req.Header.Set("Accept-Encoding", encoding)
		}
		if part != "" {
			req.Header.Set("Range", part)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	for _, ext := range []string{"js", "css"} {
		path := "/assets/main." + ext
		for _, method := range []string{"GET", "HEAD"} {
			rec := serve(method, path, "br,gzip", "")
			h := rec.Header()
			if rec.Code != 200 || h.Get("Content-Encoding") != "gzip" || h.Get("Vary") != "Accept-Encoding" ||
				h.Get("Content-Length") != strconv.Itoa(buf.Len()) || !strings.HasPrefix(h.Get("Content-Type"), map[string]string{"js": "text/javascript", "css": "text/css"}[ext]) ||
				method == "GET" && !bytes.Equal(rec.Body.Bytes(), buf.Bytes()) || method == "HEAD" && rec.Body.Len() != 0 {
				t.Fatalf("%s %s: %d %v", method, path, rec.Code, h)
			}
		}
		for _, pref := range []string{"", "identity", "gzip;q=0, *"} {
			rec := serve("GET", path, pref, "")
			if rec.Header().Get("Vary") != "Accept-Encoding" || !bytes.Equal(rec.Body.Bytes(), raw) {
				t.Fatalf("unexpected identity response for %q", pref)
			}
		}
		rec := serve("GET", path, "gzip", "bytes=2-9")
		if rec.Code != 206 || !bytes.Equal(rec.Body.Bytes(), raw[2:10]) || rec.Header().Get("Content-Encoding") != "" {
			t.Fatal("range changed")
		}
	}
	for _, path := range []string{"/", "/admin", "/assets/old.js", "/assets/icon.svg", "/assets/missing.js"} {
		rec := serve("GET", path, "gzip", "")
		if rec.Code != 200 || rec.Header().Get("Content-Encoding") != "" || !bytes.Equal(rec.Body.Bytes(), raw) {
			t.Errorf("%s: expected uncompressed response", path)
		}
	}
	for _, path := range []string{"/api/test", "/assets/main.js.gz", "/assets/main.css.gz"} {
		if serve("GET", path, "gzip", "").Code != 404 {
			t.Errorf("served %s", path)
		}
	}
	if runtime.GOOS != "windows" {
		target := filepath.Join(t.TempDir(), "external")
		if err := os.WriteFile(target, buf.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(root, "assets/missing.js.gz")); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(serve("GET", "/assets/missing.js", "gzip", "").Body.Bytes(), raw) {
			t.Fatal("linked asset outside root")
		}
	}
}
