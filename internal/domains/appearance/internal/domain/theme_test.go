package domain

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/appearance/api"
)

func TestPalette(t *testing.T) {
	for _, color := range []string{"#fff", "#000", "#ffffff", "#777777", "#ffaa00", "blue", "#abcdea;", "url(pic)", "0000000", "#00000000"} {
		if contrast(color) {
			t.Fatalf("accepted %q", color)
		}
	}
	for _, color := range []string{"#170946", "#000000", "#124d43", "#7d2941"} {
		if !contrast(color) {
			t.Errorf("rejected %q", color)
		}
	}
	in := api.Publish{CommandID: uuid.New(), Palette: api.Palette{Name: " 湖蓝 ", Accent: "#163F7A", Corners: "soft", Enabled: true}}
	if id, err := Normalize(&in); err != nil || id != uuid.Nil || in.Name != "湖蓝" || in.Accent != "#163f7a" {
		t.Fatal(in, id, err)
	}
	in.ExpectedRevision = 1
	if _, err := Normalize(&in); err == nil {
		t.Fatal("missing ID")
	}
	in.ThemeID = uuid.NewString()
	if _, err := Normalize(&in); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{strings.Repeat("学", 25), "名\n称", "\u202e标签", "   "} {
		if _, err := Label(name); err == nil {
			t.Fatal("accepted", name)
		}
	}
}
