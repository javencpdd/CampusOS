package objects

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

func TestVolumeIdentity(t *testing.T) {
	root := t.TempDir()
	id := uuid.New()
	v, err := Connect(root, id, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Connect(root, id, false); err != nil {
		t.Fatal(err)
	}
	if _, err = Connect(root, uuid.New(), true); err == nil {
		t.Fatal("reused another volume")
	}
	if err = os.Remove(filepath.Join(root, "objects", marker)); err != nil {
		t.Fatal(err)
	}
	if v.Check() == nil {
		t.Fatal("marker no longer present")
	}
	if _, err = Connect(root, id, false); err == nil {
		t.Fatal("missing marker recreated with existing data")
	}
	if err = os.WriteFile(filepath.Join(root, "objects", "existing"), []byte("unmanaged"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Connect(root, id, true); err == nil {
		t.Fatal("adopted an unknown directory")
	}
}
