package theme

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"reflect"
	"strings"
	"testing"
)

func TestStrictRoundTrip(t *testing.T) {
	for _, target := range []string{Web, Admin, Space} {
		p := New(target, "our-team")
		raw, _ := json.Marshal(p)
		got, err := Parse(raw)
		if err != nil || !reflect.DeepEqual(p, got) {
			t.Fatal(target, err)
		}
		for _, bad := range []string{string(raw) + "{}", strings.Replace(string(raw), `"engine"`, `"Engine"`, 1), strings.Replace(string(raw), `"engine":"3"`, `"engine":null`, 1), strings.Replace(string(raw), `"tokens":`, `"src":"https://outside/","tokens":`, 1), `{"name":"dup",` + string(raw[1:]), strings.Replace(string(raw), `"density":"regular",`, "", 1), strings.Repeat(" ", MaxBytes) + string(raw)} {
			if _, err := Parse([]byte(bad)); err == nil {
				t.Fatal("accepted bad package")
			}
		}
	}
}

func TestConstrainedAppearance(t *testing.T) {
	for _, mutate := range []func(*Pack){
		func(p *Pack) { p.ID = "../secret" }, func(p *Pack) { p.Engine = "4" }, func(p *Pack) { p.Name = "name\u202e!" },
		func(p *Pack) { p.Layout.Navigation = []string{"logout"} }, func(p *Pack) { p.Tokens.Accent = "url(foo)" },
		func(p *Pack) { p.Tokens.Accent = "#888888" }, func(p *Pack) { p.Tokens.Night = "#334455" },
		func(p *Pack) { p.Tokens.Motion = "script" }, func(p *Pack) { p.Layout.Regions[1] = "boards" },
		func(p *Pack) { p.Artwork = "data:image/svg+xml;base64,xxx" }, func(p *Pack) { p.Surfaces.Records = "zebra" },
		func(p *Pack) { p.Version = "1.0.1-beta" }, func(p *Pack) { p.Version = "1.01.0" },
		func(p *Pack) { *p = New(Admin, "our-team"); p.Tokens.Motion = "lively" },
		func(p *Pack) { *p = New(Admin, "our-team"); p.Surfaces.Texture = "grid" },
		func(p *Pack) { *p = New(Space, "our-team"); p.Layout.Mobile = "dock" },
	} {
		p := New(Web, "our-team")
		mutate(&p)
		if Validate(p) == nil {
			t.Fatal("invalid package accepted", p)
		}
	}
}

func TestOnlyBoundedStillImages(t *testing.T) {
	picture := func(w int) []byte {
		var buf bytes.Buffer
		if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, 64))); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	p := New(Web, "our-team")
	p.Artwork = base64.StdEncoding.EncodeToString(picture(1600))
	if err := Validate(p); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{picture(1601), append(picture(50), 1), picture(40)[:50], bytes.Repeat([]byte("a"), MaxArtBytes+1)} {
		p.Artwork = base64.StdEncoding.EncodeToString(bad)
		if Validate(p) == nil {
			t.Fatal("bad image accepted")
		}
	}
	p = New(Admin, "our-team")
	p.Logo = base64.StdEncoding.EncodeToString(picture(100))
	if Validate(p) == nil {
		t.Fatal("admin branding override")
	}
}

func FuzzParse(f *testing.F) {
	raw, _ := json.Marshal(New(Web, "hello"))
	f.Add(raw)
	f.Fuzz(func(t *testing.T, b []byte) {
		p, err := Parse(b)
		if err == nil {
			data, _ := json.Marshal(p)
			if _, err := Parse(data); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func TestWireFieldsMatchSelectedTarget(t *testing.T) {
	raw, err := Encode(New(Admin, "console"))
	if err != nil {
		t.Fatal(err)
	}
	base := string(raw)
	for _, test := range []struct{ old, new string }{
		{`"layout":{`, `"layout":{"navigation":[],`},
		{`"surfaces":{`, `"surfaces":{"list":"",`},
		{`"version":`, `"logo":"","version":`},
		{`"version":`, `"artwork":"","version":`},
		{`校园新风格`, `校园\ud800`},
		{`校园新风格`, `校园\u00a0新风格`},
	} {
		in := []byte(strings.Replace(base, test.old, test.new, 1))
		if string(in) == base {
			t.Fatal("invalid test fixture", test.old)
		}
		if _, err := Parse(in); err == nil {
			t.Error("accepted standalone", test.new)
		}
		var nested struct {
			Pack Pack `json:"pack"`
		}
		if err := json.Unmarshal([]byte(`{"pack":`+string(in)+`}`), &nested); err == nil && Validate(nested.Pack) == nil {
			t.Error("accepted nested", test.new)
		}
	}
	valid := strings.Replace(base, `校园新风格`, `校园 \ud83c\udf33`, 1)
	if pack, err := Parse([]byte(valid)); err != nil || pack.Name != "校园 🌳" {
		t.Fatal("valid scalar pair rejected", err)
	}
}
