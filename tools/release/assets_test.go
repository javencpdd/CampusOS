package main

import "testing"

func TestWebAssetSelection(t *testing.T) {
	files := []string{"assets/_main.js", "assets/_main.js.gz", "assets/main.css", "assets/main.css.gz", "favicon.svg", "index.html"}
	for _, name := range files {
		if !webAsset(name, files) {
			t.Errorf("rejected asset %q", name)
		}
	}
	for _, name := range []string{"favicon.svg.gz", "index.html.gz", "assets/extra.js.gz", "assets/new.css.gz", "assets/main.css.gz.gz", "assets/main.css.map", "assets/other/test.js", "assets/.hidden.js", "assets/../cmd.js", "assets/logo.svg", "assets/logo.svg.gz", "secret.js"} {
		if webAsset(name, files) {
			t.Errorf("selected unexpected asset %q", name)
		}
	}
}
