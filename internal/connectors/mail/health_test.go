package mail

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRelayReadinessIsBoundedAndShared(t *testing.T) {
	if (&Relay{}).Ready(t.Context()) {
		t.Fatal("missing relay was reachable")
	}
	var calls atomic.Int32
	var status atomic.Int32
	status.Store(http.StatusNoContent)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "HEAD" || r.URL.Path != "/send" || r.ContentLength != 0 ||
			r.Header.Get("Authorization") != "Bearer local" || r.Header.Get("Idempotency-Key") != "" || r.Header.Get("Cookie") != "" {
			t.Error("unexpected readiness request")
		}
		w.Header().Set("Location", "/redirect")
		w.WriteHeader(int(status.Load()))
	}))
	t.Cleanup(server.Close)
	relay := &Relay{url: server.URL + "/send", digest: "test", token: "local"}
	var group sync.WaitGroup
	for range 16 {
		group.Go(func() {
			if !relay.Ready(t.Context()) {
				t.Error("ready relay unavailable")
			}
		})
	}
	group.Wait()
	if calls.Load() != 1 {
		t.Fatal("concurrent probes were not coalesced")
	}
	for _, code := range []int32{405, 302, 403, 404, 503, 200} {
		status.Store(code)
		relay.health.until = time.Time{}
		if relay.Ready(t.Context()) != (code == 405 || code == 200) {
			t.Errorf("unexpected readiness for %d", code)
		}
	}
	if calls.Load() != 7 {
		t.Fatal("unexpected retry or redirect")
	}
	server.Close()
	relay.health.until = time.Time{}
	if relay.Ready(t.Context()) {
		t.Error("offline relay was reachable")
	}
}
