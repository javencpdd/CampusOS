// Package avatar converts a bounded original to a square PNG. No original
// metadata or bytes leave the private file store via the profile route.
package avatar

import (
	"bytes"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"

	"github.com/campusos/CampusOS/internal/domains/space/api"
)

const MaxSize = 2 << 20
const MaxEdge = 2048
const side = 256

func Thumbnail(src io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(src, MaxSize+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxSize {
		return nil, api.ErrImage
	}
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (kind != "png" && kind != "jpeg") || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > MaxEdge || cfg.Height > MaxEdge {
		return nil, api.ErrImage
	}
	pic, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil || pic.Bounds().Dx() != cfg.Width || pic.Bounds().Dy() != cfg.Height {
		return nil, api.ErrImage
	}
	length := min(cfg.Width, cfg.Height)
	x0, y0 := (cfg.Width-length)/2, (cfg.Height-length)/2
	size := min(side, length)
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			out.Set(x, y, pic.At(x0+(2*x+1)*length/(2*size), y0+(2*y+1)*length/(2*size)))
		}
	}
	var dst bytes.Buffer
	if err := png.Encode(&dst, out); err != nil {
		return nil, err
	}
	return dst.Bytes(), nil
}
