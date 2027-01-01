package adminplugins

import (
	"crypto/ed25519"
	"strings"
)

// Trust parses a comma-separated list of publisher=base64 public keys.
// An empty directory is valid and cannot accept any package.
func Trust(raw string) (map[string]ed25519.PublicKey, error) {
	keys := map[string]ed25519.PublicKey{}
	if strings.TrimSpace(raw) == "" {
		return keys, nil
	}
	seen := map[string]bool{}
	for _, pair := range strings.Split(raw, ",") {
		pub, b64, ok := strings.Cut(strings.TrimSpace(pair), "=")
		key, err := encoding.DecodeString(b64)
		if !ok || !Name(pub) || keys[pub] != nil || seen[b64] || err != nil || len(key) != ed25519.PublicKeySize || encoding.EncodeToString(key) != b64 || len(keys) >= 128 {
			return nil, ErrSignature
		}
		keys[pub] = key
		seen[b64] = true
	}
	return keys, nil
}
