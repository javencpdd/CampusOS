package domain

import (
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

func validText(s string, limit int) bool {
	return s != "" && utf8.ValidString(s) && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= limit
}

func BoardName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if !validText(name, 80) || strings.ContainsAny(name, "\r\n") {
		return "", api.ErrInvalid
	}
	return name, nil
}

func Title(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if !validText(v, 160) || strings.ContainsAny(v, "\r\n") {
		return "", api.ErrInvalid
	}
	return v, nil
}
func Body(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if !validText(v, 20000) {
		return "", api.ErrInvalid
	}
	return v, nil
}
func Text(title, body string) (string, string, error) {
	title, err := Title(title)
	if err != nil {
		return "", "", err
	}
	body, err = Body(body)
	if err != nil {
		return "", "", err
	}
	return title, body, nil
}

func Normalize(in api.NewThread) (api.NewThread, error) {
	var err error
	in.Title, in.Body, err = Text(in.Title, in.Body)
	if err != nil || in.BoardID == uuid.Nil ||
		(in.Visibility != api.Members && in.Visibility != api.Owner) {
		return api.NewThread{}, api.ErrInvalid
	}
	return in, nil
}
