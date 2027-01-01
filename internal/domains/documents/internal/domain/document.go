package domain

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/documents/api"
)

// The head is locked by owner before mutation. Last stays at the highest
// ever issued file number, even if that version was subsequently removed.
type Head struct {
	api.Reference
	Title         string
	Creator       uuid.UUID
	Current, Last int64
	Trashed       bool
}
type Version struct {
	api.File
	BindingID, ObjectID uuid.UUID
}

func (v Version) Binding() assets.Binding {
	return assets.Binding{ID: v.BindingID, ObjectID: v.ObjectID, Source: "documents"}
}
func Title(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !utf8.ValidString(s) || s == "" || utf8.RuneCountInString(s) > 100 || strings.IndexFunc(s, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)
	}) >= 0 {
		return "", api.ErrInvalid
	}
	return s, nil
}
func Positive(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 1 || n > 1<<53-1 || strconv.FormatInt(n, 10) != s {
		return 0, api.ErrInvalid
	}
	return n, nil
}
func (h Head) Require(change api.Change, trashed bool) error {
	if h.Revision != change.ExpectedRevision || h.Trashed != trashed {
		return api.ErrConflict
	}
	return nil
}
func (h Head) CheckPast(n int64) error {
	if n < 1 {
		return api.ErrInvalid
	}
	if n == h.Current {
		return api.ErrConflict
	}
	if n > h.Last {
		return api.ErrHidden
	}
	return nil
}
