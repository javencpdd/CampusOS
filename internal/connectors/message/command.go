// Package message handles the limited text command accepted from a
// preapproved external channel. Free text never becomes a model prompt.
package message

import (
	"strings"

	"github.com/campusos/CampusOS/internal/connectors/api"
)

func Parse(text string) (string, error) {
	query, ok := strings.CutPrefix(text, "查找 ")
	if !ok || strings.ContainsAny(text, "\r\n\t") || strings.TrimSpace(query) == "" {
		return "", api.ErrInvalid
	}
	return strings.TrimSpace(query), nil
}
