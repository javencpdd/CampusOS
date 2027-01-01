package domain

import (
	"strings"
	"testing"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

func TestCanonicalSessionTokens(t *testing.T) {
	token, digest := NewToken()
	other, _ := NewToken()
	if token == other || len(token) != 43 {
		t.Fatal("incorrect token format")
	}
	actual, err := TokenDigest(token)
	if err != nil || actual != digest {
		t.Fatal("token digest mismatch")
	}
	for _, s := range []string{"", token + "=", token + "\n", strings.Repeat("*", 43), strings.Repeat("A", 42) + "B"} {
		if _, err := TokenDigest(s); err == nil {
			t.Error("accepted a malformed token")
		}
	}
}

func TestAccountRules(t *testing.T) {
	base := api.CreateAccount{Kind: api.User, Login: " Author ", Password: "campus-library-2026", DisplayName: " 同学 "}
	v, err := NormalizeAccount(base)
	if err != nil || v.Login != "author" || v.DisplayName != "同学" {
		t.Fatal("account normalization failed")
	}
	for _, bad := range []string{"", strings.Repeat("a", 11), strings.Repeat("中", 25)} {
		base.Password = bad
		if _, err := NormalizeAccount(base); err == nil {
			t.Fatal("invalid password accepted")
		}
	}
}
