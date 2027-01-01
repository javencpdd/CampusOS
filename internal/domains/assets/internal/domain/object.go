package domain

import (
	"encoding/hex"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
)

const (
	Reserved  = "reserved"
	Writing   = "writing"
	Ready     = "ready"
	Trash     = "trash"
	Cancelled = "cancelled"
	Purging   = "purging"
	Gone      = "gone"
)

type Object struct {
	api.Metadata
	Owner    uuid.UUID
	State    string
	Expected string
	Digest   string
	Expired  bool
}

func Validate(in api.Reserve) (api.Reserve, string, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.CommandID == uuid.Nil || in.Size < 1 || in.Size > api.MaxSize || !utf8.ValidString(in.Name) ||
		utf8.RuneCountInString(in.Name) > 120 || len(in.Name) > 240 || strings.HasPrefix(in.Name, ".") ||
		strings.ContainsAny(in.Name, "<>:\"/\\|?*") || strings.IndexFunc(in.Name, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) >= 0 {
		return api.Reserve{}, "", api.ErrInvalid
	}
	if in.SHA256 != "" {
		if len(in.SHA256) != 64 || strings.ToLower(in.SHA256) != in.SHA256 {
			return api.Reserve{}, "", api.ErrInvalid
		}
		if _, err := hex.DecodeString(in.SHA256); err != nil {
			return api.Reserve{}, "", api.ErrInvalid
		}
	}
	n := strings.LastIndexByte(in.Name, '.')
	if n <= 0 {
		return api.Reserve{}, "", api.ErrInvalid
	}
	mime := map[string]string{".pdf": "application/pdf", ".txt": "text/plain", ".png": "image/png", ".jpeg": "image/jpeg", ".jpg": "image/jpeg"}[strings.ToLower(in.Name[n:])]
	if mime == "" {
		return api.Reserve{}, "", api.ErrInvalid
	}
	return in, mime, nil
}

func (o Object) CanRead(bound bool) bool {
	return o.State == Ready || bound && o.State == Trash
}

func (o Object) CanTrash(in api.Trash) bool {
	return o.Revision == in.ExpectedRevision && ((in.Trashed && o.State == Ready) || (!in.Trashed && o.State == Trash))
}
