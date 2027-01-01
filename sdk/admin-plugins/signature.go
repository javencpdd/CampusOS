package adminplugins

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"

	"github.com/campusos/CampusOS/sdk/strictjson"
)

const purpose = "CampusOS admin extension v1\n"

type envelope struct {
	KeyID     string `json:"keyId"`
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

type Verified struct {
	Manifest Manifest
	Digest   string
}

var encoding = base64.StdEncoding.Strict()

func Sign(raw []byte, key ed25519.PrivateKey) ([]byte, error) {
	m, err := Parse(raw)
	if err != nil {
		return nil, err
	}
	if len(key) != ed25519.PrivateKeySize || !ed25519.NewKeyFromSeed(key.Seed()).Equal(key) {
		return nil, ErrSignature
	}
	sig := ed25519.Sign(key, append([]byte(purpose), raw...))
	return json.Marshal(envelope{m.Publisher, encoding.EncodeToString(raw), encoding.EncodeToString(sig)})
}

func Verify(data []byte, keys map[string]ed25519.PublicKey) (Verified, error) {
	if len(data) > MaxEnvelope {
		return Verified{}, ErrEnvelope
	}
	e, err := strictjson.Decode[envelope](data, 0)
	if err != nil || !Name(e.KeyID) {
		return Verified{}, ErrEnvelope
	}
	key := keys[e.KeyID]
	if len(key) != ed25519.PublicKeySize {
		return Verified{}, ErrSignature
	}
	raw, err := encoding.DecodeString(e.Payload)
	if err != nil || len(raw) > MaxPayload || encoding.EncodeToString(raw) != e.Payload {
		return Verified{}, ErrEnvelope
	}
	sig, err := encoding.DecodeString(e.Signature)
	if err != nil || encoding.EncodeToString(sig) != e.Signature ||
		!ed25519.Verify(key, append([]byte(purpose), raw...), sig) {
		return Verified{}, ErrSignature
	}
	m, err := Parse(raw)
	if err != nil || m.Publisher != e.KeyID {
		return Verified{}, ErrManifest
	}
	digest := sha256.Sum256(raw)
	return Verified{m, hex.EncodeToString(digest[:])}, nil
}
