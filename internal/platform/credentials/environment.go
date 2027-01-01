// Package credentials resolves only explicit, namespaced operator references.
package credentials

import "errors"

var ErrReference = errors.New("credential unavailable")

// Tokens are resolved only in the namespace allocated to this adapter.
func Token(lookup func(string) (string, bool), prefix, ref string) (string, error) {
	if ref == "" {
		return "", nil
	}
	if len(ref) > 48 {
		return "", ErrReference
	}
	for _, r := range ref {
		if !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
			return "", ErrReference
		}
	}
	token, ok := lookup(prefix + ref)
	if !ok || len(token) == 0 || len(token) > 4096 {
		return "", ErrReference
	}
	for _, r := range token {
		if r < 33 || r > 126 {
			return "", ErrReference
		}
	}
	return token, nil
}
