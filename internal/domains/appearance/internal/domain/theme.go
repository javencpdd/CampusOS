package domain

import (
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/appearance/api"
)

// Only fixed RGB literals are accepted. Require contrast against white
// for action labels and links. No arbitrary CSS or URLs enter the palette.
func contrast(hex string) bool {
	if len(hex) != 7 || hex[0] != '#' {
		return false
	}
	n, err := strconv.ParseUint(hex[1:], 16, 24)
	if err != nil {
		return false
	}
	channel := func(v uint64) float64 {
		c := float64(v&255) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	luminance := 0.2126*channel(n>>16) + 0.7152*channel(n>>8) + 0.0722*channel(n)
	return 1.05/(luminance+0.05) >= 5
}
func Label(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !utf8.ValidString(s) || s == "" || utf8.RuneCountInString(s) > 24 || strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) || unicode.Is(unicode.Bidi_Control, r) }) >= 0 {
		return "", api.ErrInvalid
	}
	return s, nil
}
func ID(s string) (uuid.UUID, error) {
	if s == "" {
		return uuid.Nil, nil
	}
	id, err := uuid.Parse(s)
	if err != nil || id == uuid.Nil || id.String() != s {
		return uuid.Nil, api.ErrInvalid
	}
	return id, nil
}
func Normalize(in *api.Publish) (uuid.UUID, error) {
	id, err := ID(in.ThemeID)
	if err != nil || in.CommandID == uuid.Nil || in.ExpectedRevision < 0 || (id == uuid.Nil) != (in.ExpectedRevision == 0) || id == uuid.Nil && !in.Enabled {
		return uuid.Nil, api.ErrInvalid
	}
	in.Name, err = Label(in.Name)
	in.Accent = strings.ToLower(in.Accent)
	if err != nil || !contrast(in.Accent) || (in.Corners != "soft" && in.Corners != "compact") {
		return uuid.Nil, api.ErrInvalid
	}
	return id, nil
}
