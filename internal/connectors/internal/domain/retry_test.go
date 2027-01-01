package domain

import (
	"testing"
	"time"
)

func TestRetrySchedule(t *testing.T) {
	for _, status := range []int{0, 408, 429, 500, 503, 599} {
		for i, want := range []time.Duration{0, 2 * time.Second, 10 * time.Second, 0, 0} {
			if got := RetryDelay(true, i, status); got != want || RetryDelay(false, i, status) != 0 {
				t.Errorf("status=%d attempt=%d delay=%s", status, i, got)
			}
		}
	}
	for _, status := range []int{100, 200, 204, 302, 400, 403, 404, 410, 600} {
		if RetryDelay(true, 1, status) != 0 {
			t.Errorf("status=%d must not retry", status)
		}
	}
}
