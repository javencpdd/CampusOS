package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestServeApplicationAndAssetsOnly(t *testing.T) {
	root := t.TempDir()
	if _, err := Web(root); err == nil {
		t.Fatal("empty root accepted")
	}
	if err := os.Mkdir(filepath.Join(root, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"index.html": "app", "assets/test.js": "script", ".env": "private", "assets/.private": "secret"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	h, err := Web(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/", "/threads/abc", "/.env", "/assets/test.js"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		expected := "app"
		if path == "/assets/test.js" {
			expected = "script"
		}
		if w.Body.String() != expected || w.Header().Get("Content-Security-Policy") == "" {
			t.Fatalf("unexpected response %s", path)
		}
	}
	for _, path := range []string{"/assets/", "/assets/.private", "/assets/../.env", "/api/missing", "/assets/missing.js"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 404 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
	if runtime.GOOS != "windows" {
		target := filepath.Join(t.TempDir(), "outside")
		if err := os.WriteFile(target, []byte("external"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(root, "assets", "external")); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/assets/external", nil))
		if w.Code != 404 {
			t.Fatal("followed external link")
		}
	}
}

func TestApplicationsStaySeparate(t *testing.T) {
	dir := func(body string) string {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "index.html"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		return root
	}
	web, admin := dir("Web"), dir("Admin")
	for _, tc := range []struct {
		web, admin, path, want string
		status                 int
	}{
		{web, admin, "/threads/a", "Web", 200},
		{web, admin, "/admin/", "Admin", 200},
		{web, admin, "/admin/roles", "Admin", 200},
		{web, admin, "/admin/extensions", "Admin", 200},
		{web, admin, "/extension-frame", "", 404},
		{web, admin, "/extension-frame/old.js", "", 404},
		{web, admin, "/extensions", "", 404},
		{web, admin, "/extensions/old", "", 404},
		{web, "", "/admin/", "", 404},
		{"", admin, "/", "", 404},
		{"", admin, "/admin/assets/missing", "", 404},
		{web, admin, "/admin/api/session", "", 404},
	} {
		mux := http.NewServeMux()
		if err := Static(mux, tc.web, tc.admin); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status || tc.want != "" && w.Body.String() != tc.want {
			t.Errorf("%s %d %s", tc.path, w.Code, w.Body.String())
		}
	}
	if err := Static(http.NewServeMux(), web, t.TempDir()); err == nil {
		t.Fatal("empty admin dist accepted")
	}
}
