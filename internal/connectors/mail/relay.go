// Package mail accepts only a fixed transactional mail relay with durable
// idempotency. It encrypts short-lived queue entries and renders
// fixed templates. No user-supplied subject, URL or arbitrary body.
package mail

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/credentials"
	"github.com/campusos/CampusOS/internal/platform/outbound"
)

var ErrRelay = errors.New("invalid CAMPUSOS_MAIL_RELAY or mail credential")
var ErrSealed = errors.New("mail no longer available")

type config struct {
	URL        string `json:"url"`
	Credential string `json:"credential"`
	Key        string `json:"key"`
	Idempotent bool   `json:"idempotent"`
}

type Relay struct {
	url, token, digest string
	aead               cipher.AEAD
	health             relayHealth
}

func New(raw string, lookup func(string) (string, bool)) (*Relay, error) {
	if raw == "" {
		return &Relay{}, nil
	}
	if len(raw) > 4096 {
		return nil, ErrRelay
	}
	var cfg config
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&cfg) != nil || d.Decode(new(any)) != io.EOF || !cfg.Idempotent {
		return nil, ErrRelay
	}
	if _, err := outbound.Target(cfg.URL); err != nil {
		return nil, ErrRelay
	}
	secret, err := credentials.Token(lookup, "CAMPUSOS_MAIL_TOKEN_", cfg.Credential)
	if err != nil || len(secret) < 32 || len(secret) > 256 {
		return nil, ErrRelay
	}
	encoded, err := credentials.Token(lookup, "CAMPUSOS_MAIL_SEAL_", cfg.Key)
	if err != nil || encoded == secret {
		return nil, ErrRelay
	}
	key, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil || len(key) != 32 {
		return nil, ErrRelay
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, ErrRelay
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, ErrRelay
	}
	cfgBytes, _ := json.Marshal(cfg)
	sum := sha256.Sum256(cfgBytes)
	return &Relay{url: cfg.URL, token: secret, digest: hex.EncodeToString(sum[:]), aead: aead}, nil
}
func (r *Relay) Digest() string { return r.digest }

func (r *Relay) Seal(v identity.Mail) ([]byte, error) {
	if r.aead == nil || v.ID == uuid.Nil || v.Code == "" || v.Address == "" || v.ExpiresAt.IsZero() ||
		(v.Purpose != "verify" && v.Purpose != "reset" && v.Purpose != identity.MailRegistration) {
		return nil, ErrSealed
	}
	data, err := json.Marshal(v)
	if err != nil {
		return nil, ErrSealed
	}
	return r.aead.Seal(nil, nil, data, []byte(r.digest+v.ID.String())), nil
}
func (r *Relay) Open(id uuid.UUID, sealed []byte) (identity.Mail, error) {
	if r.aead == nil {
		return identity.Mail{}, ErrSealed
	}
	data, err := r.aead.Open(nil, nil, sealed, []byte(r.digest+id.String()))
	var v identity.Mail
	if err != nil || json.Unmarshal(data, &v) != nil || v.ID != id {
		return identity.Mail{}, ErrSealed
	}
	return v, nil
}
