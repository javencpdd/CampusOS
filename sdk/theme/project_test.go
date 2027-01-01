package theme

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"maps"
	"reflect"
	"testing"
)

func TestProjectRoundTrip(t *testing.T) {
	var artwork bytes.Buffer
	if err := png.Encode(&artwork, image.NewRGBA(image.Rect(0, 0, 14, 10))); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{Web, Admin, Space} {
		pack := New(target, "sample")
		if target != Admin {
			pack.Artwork = base64.StdEncoding.EncodeToString(artwork.Bytes())
		}
		if target == Web {
			pack.Logo = pack.Artwork
		}
		files, err := Sources(pack)
		if err != nil {
			t.Fatal(err)
		}
		restored, err := Assemble(files)
		if err != nil || !reflect.DeepEqual(pack, restored) {
			t.Fatal("failed round trip", target, err)
		}
		a, _ := Encode(pack)
		b, _ := Encode(restored)
		if !bytes.Equal(a, b) {
			t.Fatal("unstable build")
		}
	}
}

func TestProjectRejectsExtraMissingAndMalformedData(t *testing.T) {
	files, err := Sources(New(Web, "sample"))
	if err != nil {
		t.Fatal(err)
	}
	for name := range files {
		altered := maps.Clone(files)
		delete(altered, name)
		if _, err := Assemble(altered); err == nil {
			t.Fatal("accepted missing", name)
		}
	}
	for _, test := range []struct{ key, value string }{
		{"../file", "abc"}, {"images/artwork.svg", "abc"}, {"images/logo.png", ""}, {"images/../logo.png", "hidden"},
		{"manifest.json", `{"id":"extra",` + string(files["manifest.json"][1:])},
		{"manifest.json", `{"logo":"bad",` + string(files["manifest.json"][1:])},
		{"manifest.json", string(files["manifest.json"]) + "{}"},
		{"manifest.json", `{"engine":3}`},
		{"tokens.json", `{"mode":"system",` + string(files["tokens.json"][1:])},
		{"layout.json", string(files["layout.json"]) + `,"new":42`},
		{"surfaces.json", string(append([]byte{0xff}, files["surfaces.json"]...))},
		{"tokens.json", string(make([]byte, 65537))},
	} {
		altered := maps.Clone(files)
		altered[test.key] = []byte(test.value)
		if _, err := Assemble(altered); err == nil {
			t.Fatal("accepted malformed", test.key)
		}
	}
}
