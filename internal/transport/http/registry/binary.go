package registry

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const octets = "application/octet-stream"

// Upload is a fixed-length, bounded stream owned by the request. The use
// case checks the actual bytes received against its reservation and digest.
type Upload struct {
	Reader io.Reader
	Size   int64
}

// Attachment transfers ownership of an already authorized, validated
// immutable stream to the response writer. The registry always closes it.
type Attachment struct {
	File io.ReadCloser
	Name string
	Size int64
}

func (s *Schema) Binary() bool { return s != nil && s.Format == "binary" && s.Type == "string" }

func decodeStream(r *http.Request, op Operation, out *Upload) error {
	typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || typ != octets || r.Header.Get("Content-Encoding") != "" {
		return Problem{Status: 415, Code: "binary_required"}
	}
	if r.ContentLength > op.MaxBytes {
		return TooLarge
	}
	if r.ContentLength < 1 || len(r.TransferEncoding) != 0 {
		return BadInput
	}
	*out = Upload{Size: r.ContentLength, Reader: io.LimitReader(r.Body, r.ContentLength)}
	return nil
}

func (f Attachment) headers(h http.Header) error {
	if f.Size < 1 || f.Name == "" || !utf8.ValidString(f.Name) || strings.ContainsAny(f.Name, "/\\") || strings.IndexFunc(f.Name, unicode.IsControl) != -1 {
		return errors.New("invalid attachment")
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": f.Name})
	if disposition == "" {
		return errors.New("invalid disposition")
	}
	h.Set("Content-Type", octets)
	h.Set("Content-Disposition", disposition)
	h.Set("Content-Length", strconv.FormatInt(f.Size, 10))
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	return nil
}
