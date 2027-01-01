package mail

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

func TestMailConfigurationAndSealedSpool(t *testing.T) {
	key := make([]byte, 32)
	rand.Read(key)
	secret := rand.Text() + rand.Text()
	read := func(k string) (string, bool) {
		switch k {
		case "CAMPUSOS_MAIL_TOKEN_CODE":
			return secret, true
		case "CAMPUSOS_MAIL_SEAL_SITE":
			return base64.RawURLEncoding.EncodeToString(key), true
		}
		return "", false
	}
	const raw = `{"url":"https://mail.example/send","idempotent":true,"credential":"CODE","key":"SITE"}`
	for _, v := range []string{raw + "{}", strings.Replace(raw, "true", "false", 1), strings.Replace(raw, "https:", "http:", 1), strings.Replace(raw, "SITE", "WRONG", 1), strings.Replace(raw, "CODE", "WRONG", 1)} {
		if _, err := New(v, read); err == nil {
			t.Fatal("accepted invalid relay")
		}
	}
	relay, err := New(raw, read)
	if err != nil {
		t.Fatal(err)
	}
	msg := identity.Mail{ID: uuid.New(), Purpose: "verify", Address: "member@example.test", Code: rand.Text(), ExpiresAt: time.Now().UTC().Add(time.Minute)}
	sealed, err := relay.Seal(msg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := relay.Open(uuid.New(), sealed); err == nil {
		t.Fatal("crossed message boundary")
	}
	if v, err := relay.Open(msg.ID, sealed); err != nil || v != msg {
		t.Fatal("message read failed")
	}
	different, err := New(strings.Replace(raw, "/send", "/new", 1), read)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := different.Open(msg.ID, sealed); err == nil {
		t.Fatal("changed destination inherited queued mail")
	}
}
