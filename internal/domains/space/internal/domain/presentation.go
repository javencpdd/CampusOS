package domain

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/space/api"
)

func cleanText(s string, limit int) (string, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	return s, utf8.ValidString(s) && utf8.RuneCountInString(s) <= limit &&
		strings.IndexFunc(s, func(r rune) bool { return (r != '\n' && unicode.IsControl(r)) || unicode.Is(unicode.Bidi_Control, r) }) < 0
}

func uniqueRegions(names []string) bool {
	var previous []string
	for _, name := range names {
		if (name != "bio" && name != "note" && name != "interests") || slices.Contains(previous, name) {
			return false
		}
		previous = append(previous, name)
	}
	return true
}

func presentation(in *api.Presentation) (uuid.UUID, error) {
	if in == nil {
		return uuid.Nil, nil
	}
	id, err := normalizeID(in.TemplateID)
	if err != nil || !slices.Contains([]string{"", "jade", "ocean", "plum", "amber", "rose"}, in.Accent) ||
		!slices.Contains([]string{"", "campus", "books", "minimal", "poster", "orbit"}, in.Cover) ||
		!slices.Contains([]string{"", "portrait", "postcard", "journal"}, in.Card) ||
		(len(in.Order) != 0 && len(in.Order) != 3) || !uniqueRegions(in.Order) || !uniqueRegions(in.Hidden) {
		return uuid.Nil, api.ErrInvalid
	}
	var ok bool
	if in.Note, ok = cleanText(in.Note, 160); !ok {
		return uuid.Nil, api.ErrInvalid
	}
	if in.Interests, ok = cleanText(in.Interests, 100); !ok {
		return uuid.Nil, api.ErrInvalid
	}
	return id, nil
}

func (p Profile) ForOwner(name string) api.Profile {
	return api.Profile{Reference: p.Reference, DisplayName: name, Bio: p.Bio, HasAvatar: p.BindingID != uuid.Nil, Presentation: p.Presentation}
}

// Visibility applies to the response bytes, including the owner's
// preview of the public page. Only the settings endpoint returns all text.
func (p Profile) Public(name string) api.Profile {
	out := p.ForOwner(name)
	for _, region := range out.Presentation.Hidden {
		switch region {
		case "bio":
			out.Bio = ""
		case "note":
			out.Presentation.Note = ""
		case "interests":
			out.Presentation.Interests = ""
		}
	}
	return out
}
