package domain

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

var loginPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.@+-]{2,119}$`)

func NormalizeLogin(login string) string { return strings.ToLower(strings.TrimSpace(login)) }

func ValidLogin(login string) bool { return loginPattern.MatchString(login) }
func DisplayName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if !utf8.ValidString(name) || name == "" || utf8.RuneCountInString(name) > 80 || strings.IndexFunc(name, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) }) >= 0 {
		return "", api.ErrInvalid
	}
	return name, nil
}
func NormalizeAccount(in api.CreateAccount) (api.CreateAccount, error) {
	in.Login = NormalizeLogin(in.Login)
	var err error
	in.DisplayName, err = DisplayName(in.DisplayName)
	if in.Kind != api.User && in.Kind != api.Admin || !ValidLogin(in.Login) ||
		err != nil ||
		!ValidPassword(in.Password) {
		return api.CreateAccount{}, api.ErrInvalid
	}
	return in, nil
}
