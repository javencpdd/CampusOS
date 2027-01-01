package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

type Digest [32]byte

func SessionLifetime(kind api.Kind) time.Duration {
	switch kind {
	case api.User:
		return 12 * time.Hour
	case api.Admin:
		return time.Hour
	default:
		return 0
	}
}

// Store a one-way digest, separate from the public UUID used to reference
// this session in domain calls. Require canonical unpadded tokens.
func NewToken() (string, Digest) {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:]), sha256.Sum256(b[:])
}

func TokenDigest(raw string) (Digest, error) {
	if len(raw) != base64.RawURLEncoding.EncodedLen(32) {
		return Digest{}, api.ErrUnauthenticated
	}
	b, err := base64.RawURLEncoding.Strict().DecodeString(raw)
	if err != nil || len(b) != 32 {
		return Digest{}, api.ErrUnauthenticated
	}
	return sha256.Sum256(b), nil
}
