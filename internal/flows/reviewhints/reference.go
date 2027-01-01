package reviewhints

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"time"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
	extensions "github.com/campusos/CampusOS/internal/extensions/api"
)

// References are short-lived and sealed by a process-local key. No live
// session secret, case ID or free text is carried in the reference. A
// restart simply requires refreshing the queue.
type reference struct {
	Selection api.Selection
	Binding   extensions.Binding
	Snapshot  [32]byte
	Until     time.Time
}

func newSealer() (cipher.AEAD, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func snapshot(p api.Page) [32]byte {
	versions := make([]api.Version, len(p.Items))
	for n, i := range p.Items {
		versions[n] = i.Version
	}
	data, _ := json.Marshal(versions)
	return sha256.Sum256(data)
}

func scope(a identity.Actor) []byte {
	data, _ := json.Marshal([]any{"review-hints/v1", a.Kind, a.ID, a.SessionID, a.Revision})
	return data
}

func (s *Service) seal(a identity.Actor, ref reference) string {
	data, err := json.Marshal(ref)
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(s.key.Seal(nil, nil, data, scope(a)))
}

func (s *Service) open(a identity.Actor, value string) (reference, error) {
	var ref reference
	if !a.Is(identity.Admin) || len(value) < 1 || len(value) > 2048 {
		return ref, api.ErrHidden
	}
	data, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil {
		return ref, api.ErrHidden
	}
	plain, err := s.key.Open(nil, nil, data, scope(a))
	if err != nil || json.Unmarshal(plain, &ref) != nil {
		return ref, api.ErrHidden
	}
	if !s.now().Before(ref.Until) {
		return ref, api.ErrConflict
	}
	return ref, nil
}
