// Package machine reads an immutable operator directory. It retains only
// credential digests and never creates or consumes interactive sessions.
package machine

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/credentials"
)

var ErrDirectory = errors.New("invalid CAMPUSOS_MACHINE_CATALOG or machine credential")
var validToken = regexp.MustCompile(`^[A-Za-z0-9_-]{32,256}$`)

type entry struct {
	ID         uuid.UUID `json:"id"`
	Label      string    `json:"label"`
	Credential string    `json:"credential"`
}

type record struct {
	profile api.Machine
	digest  [32]byte
}

type Directory struct{ records []record }

func Load(raw string, lookup func(string) (string, bool)) (*Directory, error) {
	d := &Directory{}
	if raw == "" {
		return d, nil
	}
	if len(raw) > 32<<10 || !utf8.ValidString(raw) {
		return nil, ErrDirectory
	}
	var config []entry
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&config) != nil || config == nil || len(config) > 32 || dec.Decode(new(any)) != io.EOF {
		return nil, ErrDirectory
	}
	for _, item := range config {
		if item.ID == uuid.Nil || item.Label == "" || item.Label != strings.TrimSpace(item.Label) || utf8.RuneCountInString(item.Label) > 60 ||
			strings.IndexFunc(item.Label, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) }) >= 0 {
			return nil, ErrDirectory
		}
		token, err := credentials.Token(lookup, "CAMPUSOS_MACHINE_TOKEN_", item.Credential)
		if err != nil || !validToken.MatchString(token) {
			return nil, ErrDirectory
		}
		digest := sha256.Sum256([]byte(token))
		for _, r := range d.records {
			if r.profile.ID == item.ID || r.profile.Label == item.Label || r.digest == digest {
				return nil, ErrDirectory
			}
		}
		value, _ := json.Marshal(item)
		fingerprint := sha256.Sum256(value)
		d.records = append(d.records, record{profile: api.Machine{ID: item.ID, Label: item.Label, Digest: hex.EncodeToString(fingerprint[:])}, digest: digest})
	}
	return d, nil
}

func (d *Directory) Machines() []api.Machine {
	result := make([]api.Machine, len(d.records))
	for i, entry := range d.records {
		result[i] = entry.profile
	}
	return result
}

func (d *Directory) ResolveMachine(ctx context.Context, token string) (api.Machine, error) {
	if err := ctx.Err(); err != nil {
		return api.Machine{}, err
	}
	if !validToken.MatchString(token) {
		return api.Machine{}, api.ErrUnauthenticated
	}
	digest := sha256.Sum256([]byte(token))
	var result api.Machine
	for _, r := range d.records {
		if subtle.ConstantTimeCompare(r.digest[:], digest[:]) == 1 {
			result = r.profile
		}
	}
	if result.ID == uuid.Nil {
		return api.Machine{}, api.ErrUnauthenticated
	}
	return result, nil
}
