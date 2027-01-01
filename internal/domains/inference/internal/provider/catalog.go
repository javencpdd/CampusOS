// Package provider binds a managed text model to one registered connection.
package provider

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/credentials"
	"github.com/campusos/CampusOS/internal/platform/outbound"
	"github.com/campusos/CampusOS/sdk/strictjson"
)

var (
	ErrCatalog      = errors.New("invalid CAMPUSOS_MODEL_CATALOG")
	validID         = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,47}$`)
	validModel      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:+/-]{0,119}$`)
	validCredential = regexp.MustCompile(`^[A-Z0-9_]{1,48}$`)
)

type connection struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Protocol   string `json:"protocol"`
	URL        string `json:"url"`
	Credential string `json:"credential,omitempty"`
}
type model struct {
	ID         string `json:"id"`
	ProviderID string `json:"providerId"`
	Label      string `json:"label"`
	Remote     string `json:"remoteModel"`
	Capability string `json:"capability"`
	MaxTokens  int    `json:"maxOutputTokens"`
}
type directory struct {
	Version   int          `json:"version"`
	Providers []connection `json:"providers"`
	Models    []model      `json:"models"`
}

type endpoint struct {
	target     api.Target
	url, token string
}
type Catalog struct {
	entries []endpoint
	invalid bool
}

func (c *Catalog) Invalid() bool { return c.invalid }
func Disabled() *Catalog         { return &Catalog{invalid: true} }

func validLabel(s string) bool {
	return s != "" && strings.TrimSpace(s) == s && utf8.RuneCountInString(s) <= 60 &&
		strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) }) < 0
}

func New(raw string, lookup func(string) (string, bool)) (*Catalog, error) {
	c := &Catalog{}
	if raw == "" {
		return c, nil
	}
	if len(raw) > 64<<10 {
		return nil, ErrCatalog
	}
	d, err := strictjson.Decode[directory]([]byte(raw), 64)
	if err != nil || d.Version != 1 || len(d.Providers) > 16 {
		return nil, ErrCatalog
	}
	providers := map[string]connection{}
	for _, p := range d.Providers {
		if domain.ContainsPersonalKey(p.ID) || domain.ContainsPersonalKey(p.Label) || domain.ContainsPersonalKey(p.URL) ||
			!validID.MatchString(p.ID) || providers[p.ID].ID != "" || !validLabel(p.Label) || p.Protocol != "chat-completions" ||
			(p.Credential != "" && !validCredential.MatchString(p.Credential)) {
			return nil, ErrCatalog
		}
		if _, err := outbound.Target(p.URL); err != nil {
			return nil, ErrCatalog
		}
		providers[p.ID] = p
	}
	seen := map[string]bool{}
	for _, m := range d.Models {
		p, ok := providers[m.ProviderID]
		if domain.ContainsPersonalKey(m.ID) || domain.ContainsPersonalKey(m.Label) || domain.ContainsPersonalKey(m.Remote) ||
			!ok || seen[m.ID] || !validID.MatchString(m.ID) || !validLabel(m.Label) || !validModel.MatchString(m.Remote) ||
			m.MaxTokens < 32 || m.MaxTokens > 2048 || m.Capability != "text" {
			return nil, ErrCatalog
		}
		seen[m.ID] = true
		origin, _ := outbound.Target(p.URL)
		token, tokenErr := credentials.Token(lookup, "CAMPUSOS_MODEL_TOKEN_", p.Credential)
		if domain.ContainsPersonalKey(token) {
			token, tokenErr = "", credentials.ErrReference
		}
		wire, _ := json.Marshal(struct {
			Provider connection
			Model    model
		}{p, m})
		digest := sha256.Sum256(append([]byte("CampusOS admin inference v1\n"), wire...))
		t := api.Target{ID: m.ID, Label: m.Label, Model: m.Remote, ProviderID: p.ID, Provider: p.Label, Protocol: p.Protocol,
			Origin: origin, Digest: hex.EncodeToString(digest[:]), Authenticated: token != "", Ready: tokenErr == nil, MaxTokens: m.MaxTokens, Capability: m.Capability}
		c.entries = append(c.entries, endpoint{target: t, url: p.URL, token: token})
	}
	return c, nil
}
func (c *Catalog) Targets() []api.Target {
	out := make([]api.Target, len(c.entries))
	for i, e := range c.entries {
		out[i] = e.target
	}
	return out
}
