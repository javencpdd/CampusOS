package server

import (
	"io/fs"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// Prefer an explicit coding over a wildcard, including explicit refusal.
// Unknown or malformed preferences must not opt a client into gzip.
func prefersGzip(header http.Header) bool {
	var exact, anyCoding, identity float64 = -1, -1, -1
	for _, line := range header.Values("Accept-Encoding") {
		for _, item := range strings.Split(line, ",") {
			coding, params, err := mime.ParseMediaType(item)
			if err != nil {
				continue
			}
			q := 1.0
			if raw, ok := params["q"]; ok {
				q, err = strconv.ParseFloat(raw, 64)
				if err != nil || !(q >= 0 && q <= 1) {
					q = 0
				}
			}
			switch coding {
			case "gzip":
				exact = q
			case "identity":
				identity = q
			case "*":
				anyCoding = q
			}
		}
	}
	if exact < 0 {
		exact = anyCoding
	}
	return exact > 0 && exact >= identity
}

// Only serve a build-generated representation alongside its original. Range
// offsets continue to address the unencoded file, as do older builds with
// no gzip sidecars. Both representations are scoped to this application.
func compressed(w http.ResponseWriter, r *http.Request, root, name string, original fs.FileInfo) bool {
	var media string
	switch {
	case strings.HasSuffix(name, ".js"):
		media = "text/javascript; charset=utf-8"
	case strings.HasSuffix(name, ".css"):
		media = "text/css; charset=utf-8"
	default:
		return false
	}
	w.Header().Add("Vary", "Accept-Encoding")
	if r.Header.Get("Range") != "" || !prefersGzip(r.Header) || original.Size() < 1024 {
		return false
	}
	sidecar, err := os.OpenInRoot(root, name+".gz")
	if err != nil {
		return false
	}
	defer sidecar.Close()
	info, err := sidecar.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() >= original.Size() || info.ModTime().Before(original.ModTime()) {
		return false
	}
	w.Header().Set("Content-Type", media)
	w.Header().Set("Content-Encoding", "gzip")
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	http.ServeContent(w, r, name, original.ModTime(), sidecar)
	return true
}
