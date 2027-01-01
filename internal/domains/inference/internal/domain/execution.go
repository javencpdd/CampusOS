package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
)

// ContainsPersonalKey recognizes the reserved forum credential markers.
// It is an accidental-paste guard, not a classifier for arbitrary secrets.
func ContainsPersonalKey(s string) bool {
	lower := strings.ToLower(s)
	return strings.Contains(lower, "cosd1_") || strings.Contains(lower, "cosa1_")
}

// Model text must remain legible in both the preview and plain-text reply.
func ValidModelText(s string) bool {
	return utf8.ValidString(s) && strings.TrimSpace(s) != "" && !ContainsPersonalKey(s) &&
		strings.IndexFunc(s, func(r rune) bool {
			switch r {
			case '\r', '\n', '\t':
				return false
			}
			return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)
		}) < 0
}

// Only a single manually provided user message may leave the site.
func ValidateTrial(in api.Trial) error {
	if !Valid(in.Change) || in.SceneID != api.Scene || !in.Confirmed || len(in.TargetDigest) != 64 ||
		!ValidModelText(in.Prompt) || utf8.RuneCountInString(in.Prompt) > 2000 {
		return api.ErrInvalid
	}
	return nil
}

type End struct {
	State  string
	Reason string
	Size   int
}

func (e End) WasSent() bool { return e.State != "cancelled" }
