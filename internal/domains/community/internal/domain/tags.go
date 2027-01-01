package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

type Tag struct{ Norm, Display string }

func ParseTag(raw string) (Tag, error) {
	if !utf8.ValidString(raw) || strings.IndexFunc(raw, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || unicode.Is(unicode.Cf, r)
	}) >= 0 {
		return Tag{}, api.ErrInvalid
	}
	display := strings.TrimSpace(norm.NFKC.String(raw))
	if !validText(display, 24) {
		return Tag{}, api.ErrInvalid
	}
	key := norm.NFKC.String(cases.Fold().String(display))
	if !validText(key, 96) {
		return Tag{}, api.ErrInvalid
	}
	return Tag{Norm: key, Display: display}, nil
}

func Tags(raw []string) ([]Tag, error) {
	tags := make([]Tag, 0, 5)
	seen := map[string]bool{}
	for _, text := range raw {
		tag, err := ParseTag(text)
		if err != nil {
			return nil, err
		}
		if seen[tag.Norm] {
			continue
		}
		if len(tags) == 5 {
			return nil, api.ErrInvalid
		}
		tags = append(tags, tag)
		seen[tag.Norm] = true
	}
	return tags, nil
}
