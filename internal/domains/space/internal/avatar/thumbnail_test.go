package avatar

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/campusos/CampusOS/internal/domains/space/api"
)

func TestThumbnail(t *testing.T) {
	for _, size := range [][2]int{{512, 400}, {100, 190}, {2049, 10}} {
		var src bytes.Buffer
		if err := jpeg.Encode(&src, image.NewRGBA(image.Rect(0, 0, size[0], size[1])), nil); err != nil {
			t.Fatal(err)
		}
		raw, err := Thumbnail(&src)
		if size[0] > MaxEdge {
			if err != api.ErrImage {
				t.Fatal("large image accepted")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := png.Decode(bytes.NewReader(raw))
		n := min(size[0], size[1], 256)
		if err != nil || decoded.Bounds() != image.Rect(0, 0, n, n) {
			t.Fatal("incorrect avatar size", err)
		}
	}
	for _, bad := range [][]byte{[]byte("not an image"), make([]byte, MaxSize+1)} {
		if _, err := Thumbnail(bytes.NewReader(bad)); err != api.ErrImage {
			t.Fatal(err)
		}
	}
}
