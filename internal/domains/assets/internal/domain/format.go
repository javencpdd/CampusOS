package domain

import (
	"bufio"
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"unicode/utf8"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
)

// Validate the supported file family without evaluating scripts, rendering
// PDFs or decompressing a full bitmap. Originals are always downloads.
func ValidateContent(src io.ReadSeeker, kind string, size int64) error {
	if size < 1 || size > api.MaxSize {
		return api.ErrInvalid
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return err
	}
	switch kind {
	case "application/pdf":
		var header [8]byte
		if _, err := io.ReadFull(src, header[:]); err != nil || !bytes.HasPrefix(header[:], []byte("%PDF-")) ||
			(header[5] != '1' && header[5] != '2') || header[6] != '.' || header[7] < '0' || header[7] > '9' {
			return api.ErrInvalid
		}
		if _, err := src.Seek(max(int64(0), size-1024), io.SeekStart); err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(src, 1024))
		if err != nil || !bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
			return api.ErrInvalid
		}
	case "image/png", "image/jpeg":
		cfg, format, err := image.DecodeConfig(src)
		if err != nil || "image/"+format != kind || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 12000 || cfg.Height > 12000 || int64(cfg.Width)*int64(cfg.Height) > 40_000_000 {
			return api.ErrInvalid
		}
	case "text/plain":
		input := bufio.NewReader(src)
		for {
			r, n, err := input.ReadRune()
			if err == io.EOF {
				break
			}
			if err != nil || r == 0 || r == utf8.RuneError && n == 1 {
				return api.ErrInvalid
			}
		}
	default:
		return api.ErrInvalid
	}
	return nil
}
