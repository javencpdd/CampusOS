package domain

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

const (
	Verify = "verify"
	Reset  = "reset"
)

type Challenge struct {
	ID      uuid.UUID
	Subject api.Actor
	Purpose string
	Token   Digest
	Address Digest
}

type RegistrationChallenge struct {
	ID      uuid.UUID
	Token   Digest
	Address Digest
}

// A contact is a single ASCII mailbox. Never allow display names, multiple
// recipients or header control characters into the mail adapter.
func Mailbox(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if len(text) > 254 || strings.ContainsAny(raw, "\x00\r\n\t") {
		return "", api.ErrInvalid
	}
	for _, r := range text {
		if r < 33 || r > 126 {
			return "", api.ErrInvalid
		}
	}
	address, err := mail.ParseAddress(text)
	user, host, ok := strings.Cut(text, "@")
	if !ok || err != nil || address.Name != "" || address.Address != text || len(user) > 64 || !strings.Contains(host, ".") || strings.ContainsAny(text, "<>()[]:;,\\\"") {
		return "", api.ErrInvalid
	}
	return user + "@" + strings.ToLower(host), nil
}

func MaskAddress(text string) string {
	local, host, ok := strings.Cut(text, "@")
	if !ok || local == "" {
		return ""
	}
	return local[:1] + "***@" + host
}

func ValidPassword(password string) bool {
	return utf8.ValidString(password) && len(password) <= 72 && utf8.RuneCountInString(password) >= 12 && strings.TrimSpace(password) != ""
}
