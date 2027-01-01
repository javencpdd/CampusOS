package api

import "time"

// Session contains the bearer secret only at issuance. Transport puts it
// into an HTTP-only cookie. JSON responses never contain the raw secret.
type Session struct {
	Account   Account   `json:"account"`
	ExpiresAt time.Time `json:"expiresAt"`
	Token     string    `json:"-"`
}
