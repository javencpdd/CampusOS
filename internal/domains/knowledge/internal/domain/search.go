package domain

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

type Candidate struct {
	Key      uuid.UUID
	Time     time.Time
	Citation api.Citation
}

func Search(in api.Search, guest bool) (api.Search, error) {
	if guest && in.Area != "material" {
		return api.Search{}, api.ErrInvalid
	}
	switch in.Area {
	case "all", Threads, Materials, Documents:
	default:
		return api.Search{}, api.ErrInvalid
	}
	in.Query = Normalize(in.Query)
	n := utf8.RuneCountInString(in.Query)
	if n < 2 || n > 64 || strings.IndexFunc(in.Query, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) }) >= 0 {
		return api.Search{}, api.ErrInvalid
	}
	return in, nil
}

func (s Source) Reading(kind string) api.Reading {
	return api.Reading{Source: api.Citation{Kind: kind, ID: s.Reference.ID, Revision: s.Reference.Revision, ScopeRevision: s.Scope.Revision},
		Title: s.Title, Origin: s.Origin, Time: s.Time, Body: s.Body}
}

func excerpt(body string, at int) string {
	text := []rune(body)
	begin := max(at-42, 0)
	end := min(len(text), begin+146)
	begin = max(0, end-146)
	out := string(text[begin:end])
	if begin > 0 {
		out = "…" + out
	}
	if end < len(text) {
		out += "…"
	}
	return out
}

// Map the folded text offset back to a starting character in the original
// passage. Preserve context for a short excerpt around a deep match.
func passageStart(raw string, offset int) int {
	if utf8.RuneCountInString(raw) <= 2000 {
		return 0
	}
	at, folded := 0, 0
	gap := false
	for _, r := range raw {
		if unicode.IsSpace(r) {
			gap = folded > 0
		} else {
			if gap {
				folded++
				gap = false
			}
			if folded >= offset {
				return max(0, at-400)
			}
			folded++
		}
		at++
	}
	return 0
}

// Validate literal order and take the preview from the current source.
// Map case-folded byte offsets back through runes for mixed UTF-8 text.
func Match(doc api.Reading, q string) (api.Hit, bool) {
	body := strings.Join(strings.Fields(doc.Body), " ")
	text := strings.ToLower(body)
	offset := strings.Index(text, q)
	if offset < 0 {
		if !strings.Contains(Normalize(doc.Title), q) && (doc.Source.Kind == Documents || !strings.Contains(Normalize(doc.Origin), q)) {
			return api.Hit{}, false
		}
		offset = 0
	}
	match := utf8.RuneCountInString(text[:offset])
	return api.Hit{Source: doc.Source, Title: doc.Title, Origin: doc.Origin, Time: doc.Time,
		Summary: excerpt(body, match), PassageStart: passageStart(doc.Body, match)}, true
}
