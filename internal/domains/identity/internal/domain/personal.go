package domain

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/google/uuid"
)

type PersonalPolicy struct {
	api.PersonalSettings
	ID    uuid.UUID
	Epoch int64
}

func ValidBudget(x api.PersonalUpdate) bool {
	return x.CommandID != uuid.Nil && x.ExpectedRevision > 0 && x.ExpectedRevision < 1<<53 &&
		x.Reads >= 1 && x.Reads <= 600 && x.Searches >= 1 && x.Searches <= 120 && x.Writes >= 1 && x.Writes <= 120 &&
		x.Concurrent >= 1 && x.Concurrent <= 8 && x.DailyBytes > 0 && x.DailyBytes <= 10<<30
}

func DeviceLabel(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 60 ||
		strings.IndexFunc(name, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) }) >= 0 {
		return "", api.ErrInvalid
	}
	return name, nil
}

func NormalizeAccess(a api.Authorization) (api.Authorization, error) {
	if len(a.Scopes) == 0 || len(a.Scopes) > 8 {
		return api.Authorization{}, api.ErrInvalid
	}
	a.Scopes = slices.Clone(a.Scopes)
	slices.Sort(a.Scopes)
	for i, scope := range a.Scopes {
		if !api.IsPersonalScope(scope) || i > 0 && a.Scopes[i-1] == scope {
			return api.Authorization{}, api.ErrInvalid
		}
	}
	r := &a.Resources
	for _, set := range []*api.ResourceSet{&r.Boards, &r.Documents, &r.Files} {
		if len(set.IDs) > 100 || set.All && len(set.IDs) != 0 {
			return api.Authorization{}, api.ErrInvalid
		}
		set.IDs = append([]uuid.UUID{}, set.IDs...)
		slices.SortFunc(set.IDs, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
		for i, id := range set.IDs {
			if id == uuid.Nil || i > 0 && set.IDs[i-1] == id {
				return api.Authorization{}, api.ErrInvalid
			}
		}
	}
	if r.CreatePosts && !a.Has(api.MineWrite) || (r.CreateFiles || r.CreateDocuments) && !a.Has(api.FilesWrite) {
		return api.Authorization{}, api.ErrInvalid
	}
	return a, nil
}

func Subset(child, parent api.Authorization) bool {
	for _, s := range child.Scopes {
		if !parent.Has(s) {
			return false
		}
	}
	check := func(sub, sup api.ResourceSet) bool {
		if sup.All {
			return true
		}
		if sub.All {
			return false
		}
		for _, id := range sub.IDs {
			if !sup.Allows(id) {
				return false
			}
		}
		return true
	}
	a, b := child.Resources, parent.Resources
	return (!a.CreatePosts || b.CreatePosts) && (!a.CreateDocuments || b.CreateDocuments) && (!a.CreateFiles || b.CreateFiles) &&
		check(a.Boards, b.Boards) && check(a.Documents, b.Documents) && check(a.Files, b.Files)
}

func SameAccess(a, b api.Authorization) bool { return Subset(a, b) && Subset(b, a) }

func AllowsAction(a api.Authorization, action string) bool {
	switch action {
	case api.PersonalSession:
		return true
	case api.PersonalDiscover:
		return a.Has(api.CampusRead) || a.Has(api.MineWrite)
	default:
		return api.IsPersonalScope(action) && a.Has(action)
	}
}

// Device and access credentials have disjoint encodings. A non-secret row
// identifier supports lookup, while the independently random proof is never stored.
type Proof struct {
	ID     uuid.UUID
	Digest [32]byte
	Device bool
}

func prefix(device bool) string {
	if device {
		return "cosd1_"
	}
	return "cosa1_"
}

func NewProof(id uuid.UUID, device bool) (Proof, string) {
	var data [32]byte
	rand.Read(data[:])
	value := prefix(device) + id.String() + "." + base64.RawURLEncoding.EncodeToString(data[:])
	return Proof{ID: id, Digest: sha256.Sum256([]byte(value)), Device: device}, value
}

func ParseProof(raw string, device bool) (Proof, error) {
	rest, ok := strings.CutPrefix(raw, prefix(device))
	if !ok || len(rest) != 80 || rest[36] != '.' {
		return Proof{}, api.ErrUnauthenticated
	}
	id, err := uuid.Parse(rest[:36])
	if err != nil || id == uuid.Nil || id.String() != rest[:36] {
		return Proof{}, api.ErrUnauthenticated
	}
	data, err := base64.RawURLEncoding.Strict().DecodeString(rest[37:])
	if err != nil || len(data) != 32 {
		return Proof{}, api.ErrUnauthenticated
	}
	return Proof{ID: id, Digest: sha256.Sum256([]byte(raw)), Device: device}, nil
}
