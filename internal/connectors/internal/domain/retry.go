package domain

import "time"

// RetryDelay is shared by webhook delivery and the idempotent mail relay.
// A zero duration means that the sender must stop and keep the outcome unknown.
func RetryDelay(idempotent bool, attempt, status int) time.Duration {
	if !idempotent || !(status == 0 || status == 408 || status == 429 || status >= 500 && status < 600) {
		return 0
	}
	switch attempt {
	case 1:
		return 2 * time.Second
	case 2:
		return 10 * time.Second
	default:
		return 0
	}
}
