package domain

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
)

func TestSupportedFamilies(t *testing.T) {
	sample := image.NewRGBA(image.Rect(0, 0, 15, 10))
	var p, j bytes.Buffer
	if err := png.Encode(&p, sample); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&j, sample, nil); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		kind  string
		value []byte
		ok    bool
	}{
		{"image/png", p.Bytes(), true}, {"image/jpeg", j.Bytes(), true}, {"image/png", j.Bytes(), false},
		{"image/png", []byte("image"), false}, {"text/plain", []byte("研讨会\n周六"), true},
		{"text/plain", []byte{'a', 0, 'b'}, false}, {"text/plain", []byte{255}, false},
		{"application/pdf", []byte("%PDF-1.7\n%%EOF\n"), true},
		{"application/pdf", []byte("%PDF-1.7\n"), false}, {"application/pdf", []byte("file %%EOF"), false},
		{"image/svg+xml", []byte("<svg />"), false},
	} {
		if ok := ValidateContent(bytes.NewReader(tc.value), tc.kind, int64(len(tc.value))) == nil; ok != tc.ok {
			t.Errorf("family %s length %d", tc.kind, len(tc.value))
		}
	}
}

func TestReservationMetadata(t *testing.T) {
	in := api.Reserve{CommandID: uuid.New(), Name: " 校园风景.JPEG ", Size: api.MaxSize}
	out, kind, err := Validate(in)
	if err != nil || kind != "image/jpeg" || out.Name != "校园风景.JPEG" {
		t.Fatal(out, kind, err)
	}
	for _, name := range []string{"", ".pdf", "../a.txt", "x\\b.txt", "secret\rname.txt", "文件\u202e.txt", "a.exe", "a.html", "folder:a.txt", strings.Repeat("x", 121) + ".txt"} {
		in.Name = name
		if _, _, err := Validate(in); err == nil {
			t.Fatalf("accepted invalid name %q", name)
		}
	}
	in.Name = "hello.txt"
	for _, sum := range []string{"hex", strings.Repeat("z", 64), strings.Repeat("A", 64)} {
		in.SHA256 = sum
		if _, _, err := Validate(in); err == nil {
			t.Fatal("invalid digest")
		}
	}
}
