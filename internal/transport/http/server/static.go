package server

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"strings"
)

// Static mounts independent applications. Reserve the admin prefix even
// when only the user app is configured, so its fallback cannot handle it.
func Static(mux *http.ServeMux, webRoot, adminRoot string) error {
	if adminRoot != "" {
		admin, err := Web(adminRoot)
		if err != nil {
			return errors.New("CAMPUSOS_ADMIN_DIST must contain a regular index.html")
		}
		mux.Handle("/admin/", http.StripPrefix("/admin", admin))
	} else {
		mux.Handle("/admin/", http.NotFoundHandler())
	}
	// Retired client extension URLs must never fall through to the SPA.
	for _, prefix := range []string{"/extension-frame", "/extensions"} {
		mux.Handle(prefix, http.NotFoundHandler())
		mux.Handle(prefix+"/", http.NotFoundHandler())
	}
	if webRoot != "" {
		web, err := Web(webRoot)
		if err != nil {
			return err
		}
		mux.Handle("/", web)
	}
	return nil
}

// Web serves a Vite distribution on the same origin as the API. Static files
// are restricted to the asset namespace. Unknown client routes receive the
// HTML entry point, never a directory listing or a file from the host.
func Web(root string) (http.Handler, error) {
	file, err := os.OpenInRoot(root, "index.html")
	if err != nil {
		return nil, errors.New("CAMPUSOS_WEB_DIST must contain index.html")
	}
	stat, err := file.Stat()
	file.Close()
	if err != nil || !stat.Mode().IsRegular() {
		return nil, errors.New("invalid web entry point")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/")
		if strings.HasPrefix(name, "api/") || name == "api" {
			http.NotFound(w, r)
			return
		}
		if !strings.HasPrefix(name, "assets/") && name != "favicon.svg" {
			name = "index.html"
		}
		if strings.HasSuffix(name, ".gz") || !fs.ValidPath(name) || strings.Contains(name, `\`) || strings.Contains(name, "/.") {
			http.NotFound(w, r)
			return
		}
		f, err := os.OpenInRoot(root, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; img-src 'self' data: blob:; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			if compressed(w, r, root, name, info) {
				return
			}
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeContent(w, r, name, info.ModTime(), f)
	}), nil
}
