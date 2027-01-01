package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

type Sessions interface {
	Resolve(context.Context, api.Kind, string) (api.Session, error)
}

func CookieName(kind api.Kind) string {
	if kind == api.Admin {
		return "campusos_admin"
	}
	return "campusos_user"
}

func Token(r *http.Request, kind api.Kind) string {
	c := r.CookiesNamed(CookieName(kind))
	if len(c) != 1 {
		return ""
	}
	return c[0].Value
}

func SessionCookie(kind api.Kind, token string, expires time.Time, secure bool) *http.Cookie {
	path := "/api/"
	if kind == api.Admin {
		path = "/api/admin/"
	}
	c := &http.Cookie{Name: CookieName(kind), Value: token, Path: path, HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: secure, Expires: expires}
	if token == "" {
		c.MaxAge = -1
	}
	return c
}
