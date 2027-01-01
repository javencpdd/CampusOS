// Package adminplugins defines the signed, declarative management package protocol.
package adminplugins

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/campusos/CampusOS/sdk/strictjson"
)

const (
	Capability  = "moderation.queue-hints"
	MaxEnvelope = 384 << 10
	MaxPayload  = 256 << 10
	MaxRules    = 64
)

var (
	states         = []string{"pending", "appealed", "escalated", "dismissed", "withdrawn", "restored", "upheld"}
	counts         = []string{"one", "two-four", "five-plus"}
	ages           = []string{"under-1h", "one-24h", "over-24h"}
	ErrManifest    = errors.New("invalid management manifest")
	ErrSignature   = errors.New("untrusted management package")
	ErrEnvelope    = errors.New("invalid management envelope")
	namePattern    = regexp.MustCompile(`^[a-z][a-z0-9-]{0,47}$`)
	versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,8})(\.(0|[1-9][0-9]{0,8})){2}$`)
)

type Manifest struct {
	Format     int    `json:"format"`
	Target     string `json:"target"`
	Publisher  string `json:"publisher"`
	ID         string `json:"id"`
	Version    string `json:"version"`
	HostAPI    int    `json:"hostApi"`
	Capability string `json:"capability"`
	Rules      []Rule `json:"rules"`
}

type Rule struct {
	When Filter `json:"when"`
	Hint string `json:"hint"`
}

type Filter struct {
	State     string `json:"state,omitempty"`
	CountBand string `json:"countBand,omitempty"`
	AgeBand   string `json:"ageBand,omitempty"`
}

func Name(s string) bool { return namePattern.MatchString(s) }

func Parse(raw []byte) (Manifest, error) {
	if len(raw) > MaxPayload {
		return Manifest{}, ErrManifest
	}
	m, err := strictjson.Decode[Manifest](raw, MaxRules)
	if err != nil || m.Format != 1 || m.Target != "admin" || !Name(m.Publisher) || !Name(m.ID) ||
		!versionPattern.MatchString(m.Version) || m.HostAPI != 1 || m.Capability != Capability || len(m.Rules) == 0 {
		return Manifest{}, ErrManifest
	}
	for _, r := range m.Rules {
		f := r.When
		if f == (Filter{}) ||
			(f.State != "" && !slices.Contains(states, f.State)) ||
			(f.CountBand != "" && !slices.Contains(counts, f.CountBand)) ||
			(f.AgeBand != "" && !slices.Contains(ages, f.AgeBand)) ||
			!slices.Contains([]string{"backlog", "independent-review", "multiple-reports"}, r.Hint) {
			return Manifest{}, ErrManifest
		}
	}
	return m, nil
}

// Compare orders two validated major.minor.patch versions numerically.
func Compare(a, b string) int {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range x {
		n, _ := strconv.Atoi(x[i])
		m, _ := strconv.Atoi(y[i])
		if n < m {
			return -1
		}
		if n > m {
			return 1
		}
	}
	return 0
}
