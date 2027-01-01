package theme

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"image/png"
	"strings"
)

// Only small, single-frame PNGs. Reject text chunks (including compressed
// metadata), additional images and trailing data before decoding pixels.
func imageOK(encoded string, limit, w, h int) error {
	if encoded == "" {
		return nil
	}
	invalid := errors.New("invalid or oversized PNG")
	if len(encoded) > base64.StdEncoding.EncodedLen(limit) || strings.ContainsAny(encoded, "\r\n") {
		return invalid
	}
	data, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(data) > limit || len(data) < 33 {
		return invalid
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > w || cfg.Height > h {
		return invalid
	}
	rest := data[8:]
	for len(rest) > 0 {
		if len(rest) < 12 {
			return invalid
		}
		size := binary.BigEndian.Uint32(rest)
		if size > uint32(len(rest)-12) {
			return invalid
		}
		switch string(rest[4:8]) {
		case "IHDR", "PLTE", "IDAT", "tRNS", "sRGB", "gAMA", "cHRM", "pHYs":
		case "IEND":
			if len(rest) != 12 || size != 0 {
				return invalid
			}
		default:
			return invalid
		}
		rest = rest[size+12:]
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		return invalid
	}
	return nil
}
