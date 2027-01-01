// Package webhook owns the fixed outbound protocol and signing keys.
// User-supplied events can never change the target URL or HTTP headers.
package webhook

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/platform/credentials"
	"github.com/campusos/CampusOS/internal/platform/outbound"
)

var ErrCatalog = errors.New("invalid CAMPUSOS_WEBHOOK_CATALOG or webhook credential")

type entry struct {
	ID         uuid.UUID `json:"id"`
	Label      string    `json:"label"`
	URL        string    `json:"url"`
	Credential string    `json:"credential"`
	Idempotent bool      `json:"idempotent"`
}

type receiver struct {
	endpoint api.Endpoint
	key      string
}

type Catalog struct{ items []receiver }

func New(raw string, lookup func(string) (string, bool)) (*Catalog, error) {
	catalog := &Catalog{}
	if raw == "" {
		return catalog, nil
	}
	if len(raw) > 32<<10 || !utf8.ValidString(raw) {
		return nil, ErrCatalog
	}
	var list []entry
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&list) != nil || d.Decode(new(any)) != io.EOF || list == nil || len(list) > 32 {
		return nil, ErrCatalog
	}
	for _, e := range list {
		if _, err := outbound.Target(e.URL); err != nil || e.ID == uuid.Nil || e.Label == "" || e.Label != strings.TrimSpace(e.Label) || utf8.RuneCountInString(e.Label) > 60 ||
			strings.IndexFunc(e.Label, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) }) >= 0 {
			return nil, ErrCatalog
		}
		key, err := credentials.Token(lookup, "CAMPUSOS_WEBHOOK_KEY_", e.Credential)
		if err != nil || len(key) < 32 || len(key) > 256 {
			return nil, ErrCatalog
		}
		for _, known := range catalog.items {
			if known.endpoint.ID == e.ID || known.endpoint.Label == e.Label || known.endpoint.Destination == e.URL || known.key == key {
				return nil, ErrCatalog
			}
		}
		data, _ := json.Marshal(e)
		digest := sha256.Sum256(data)
		v := api.Endpoint{ID: e.ID, Label: e.Label, Destination: e.URL, Digest: hex.EncodeToString(digest[:]), Idempotent: e.Idempotent}
		catalog.items = append(catalog.items, receiver{v, key})
	}
	return catalog, nil
}

func (c *Catalog) Endpoints() []api.Endpoint {
	out := make([]api.Endpoint, len(c.items))
	for i, r := range c.items {
		out[i] = r.endpoint
	}
	return out
}
