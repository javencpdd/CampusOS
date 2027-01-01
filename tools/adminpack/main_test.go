package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestAuthorRoundtrip(t *testing.T) {
	dir := t.TempDir()
	seed, manifest, pkg := dir+"/seed", "../../plugins/admin/review-hints/manifest.json", dir+"/queue.cosadmin"
	out := new(bytes.Buffer)
	if err := run([]string{"keygen", "campus", seed}, out); err != nil {
		t.Fatal(err)
	}
	t.Setenv(keyEnv, strings.TrimSpace(strings.TrimPrefix(out.String(), keyEnv+"=")))
	if st, err := os.Stat(seed); err != nil || st.Mode().Perm()&0077 != 0 {
		t.Fatal("unsafe key")
	}
	for _, a := range [][]string{{"check", manifest}, {"pack", seed, manifest, pkg}, {"verify", pkg}} {
		if err := run(a, out); err != nil {
			t.Fatal(err)
		}
	}
	if err := run([]string{"keygen", "campus", seed}, out); err == nil {
		t.Fatal("overwrote seed")
	}
	t.Setenv(keyEnv, "")
	if err := run([]string{"verify", pkg}, out); err == nil {
		t.Fatal("accepted without trust")
	}
}
