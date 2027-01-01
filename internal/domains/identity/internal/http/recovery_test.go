package http

import "testing"

func TestRecoveryPeerQuota(t *testing.T) {
	var limit quota
	for range 30 {
		if !limit.allowAt("127.0.0.1:8080", 10) {
			t.Fatal("refused before quota")
		}
	}
	if limit.allowAt("127.0.0.1:9090", 10) || !limit.allowAt("127.0.0.2:9090", 10) || !limit.allowAt("127.0.0.1:9090", 11) {
		t.Fatal("quota not isolated by peer")
	}
}
