package paging

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strconv"
	"unicode/utf8"
)

func Limit(raw string) (int, error) {
	if raw == "" {
		return Size, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 50 || strconv.Itoa(n) != raw {
		return 0, errors.New("invalid page size")
	}
	return n, nil
}

// Text positions contain only a previously delivered label (or public ID).
// Include the selection in their checksum to prohibit accidental reuse.
func Text(scope, value string) string {
	sum := sha256.Sum256([]byte(scope + "\x00" + value))
	return base64.RawURLEncoding.EncodeToString(append(sum[:16:16], []byte(value)...))
}
func ParseText(scope, cursor string) (string, error) {
	if cursor == "" {
		return "", nil
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil || len(raw) <= 16 || len(raw) > 512 || !utf8.Valid(raw[16:]) || Text(scope, string(raw[16:])) != cursor {
		return "", errors.New("invalid page position")
	}
	return string(raw[16:]), nil
}
