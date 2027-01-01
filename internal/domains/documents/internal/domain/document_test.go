package domain

import (
	"strings"
	"testing"

	"github.com/campusos/CampusOS/internal/domains/documents/api"
)

func TestTitleAndVersion(t *testing.T) {
	if v, err := Title("  讲义 🐦  "); err != nil || v != "讲义 🐦" {
		t.Fatal(v, err)
	}
	for _, bad := range []string{"", " ", "考\n试", "中\u202e文", string([]byte{255}), strings.Repeat("课", 101)} {
		if _, err := Title(bad); err != api.ErrInvalid {
			t.Fatalf("accepted %q", bad)
		}
	}
	if n, err := Positive("2"); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	for _, s := range []string{"", "0", "01", "+2", "-3", "1.2", "9007199254740992"} {
		if _, err := Positive(s); err != api.ErrInvalid {
			t.Fatalf("accepted number %q", s)
		}
	}
}
func TestHeadChecks(t *testing.T) {
	h := Head{Reference: api.Reference{Revision: 5}, Current: 2, Last: 4}
	if h.CheckPast(1) != nil || h.CheckPast(3) != nil || h.CheckPast(2) != api.ErrConflict || h.CheckPast(5) != api.ErrHidden || h.CheckPast(0) != api.ErrInvalid {
		t.Fatal("invalid past selection")
	}
	if h.Require(api.Change{ExpectedRevision: 5}, false) != nil || h.Require(api.Change{ExpectedRevision: 4}, false) != api.ErrConflict || h.Require(api.Change{ExpectedRevision: 5}, true) != api.ErrConflict {
		t.Fatal("invalid document preconditions")
	}
}
