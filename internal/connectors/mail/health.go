package mail

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/campusos/CampusOS/internal/platform/outbound"
)

// One bounded check per relay, shared by all requests. No recipient,
// verification code or browser headers are sent to the configured URL.
type relayHealth struct {
	mu    sync.Mutex
	until time.Time
	ready bool
}

func (r *Relay) Ready(ctx context.Context) bool {
	if r.digest == "" {
		return false
	}
	h := &r.health
	h.mu.Lock()
	defer h.mu.Unlock()
	if time.Now().Before(h.until) {
		return h.ready
	}
	// A canceled browser request must not make registration unavailable
	// for everyone else. Bound the shared check separately.
	probe, cancel := context.WithTimeout(context.WithoutCancel(ctx), 1500*time.Millisecond)
	defer cancel()
	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+r.token)
	status, err := outbound.Head(probe, r.url, headers)
	// A POST-only endpoint can legitimately reject HEAD with 405.
	h.ready = err == nil && (status >= 200 && status < 300 || status == http.StatusMethodNotAllowed)
	h.until = time.Now().Add(5 * time.Second)
	return h.ready
}
