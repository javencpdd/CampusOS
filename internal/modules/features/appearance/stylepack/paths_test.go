package stylepack

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestSourceRepositoriesKeepIndependentRootsAcrossEnvironmentChanges(t *testing.T) {
	roots := []string{filepath.Join(t.TempDir(), "资源 A"), filepath.Join(t.TempDir(), "resources B")}
	repositories := []SourceRepository{NewSourceRepository(roots[0]), NewSourceRepository(roots[1])}
	for i, repo := range repositories {
		bundle := BuildExample("personal-space", "pinned-pack", fmt.Sprint("Pack ", i), "Title", "Bio", "#2563eb", "#ffffff", "#f8fafc")
		for name, body := range bundle.Files {
			p := filepath.Join(repo.SourceDir("personal-space", "pinned-pack"), filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(body), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Setenv("RESOURCE_DIR", t.TempDir())
	errors := make(chan error, 8)
	var wg sync.WaitGroup
	for i, repo := range repositories {
		for range 4 {
			wg.Add(1)
			go func(i int, repo SourceRepository) {
				defer wg.Done()
				items, packages, err := repo.SnapshotSourcePacksStrict("personal-space")
				if err != nil || len(items) != 1 || !items[0].Validation.Valid || items[0].DisplayName != fmt.Sprint("Pack ", i) || packages["pinned-pack"] == nil {
					errors <- fmt.Errorf("repository %d selected another deployment: %v", i, err)
				}
			}(i, repo)
		}
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		t.Error(err)
	}
	if (SourceRepository{}).ResourceDir() != DefaultResourceDir || NewSourceRepository("").ResourceDir() != DefaultResourceDir {
		t.Fatal("zero/empty repository consulted environment")
	}
}
