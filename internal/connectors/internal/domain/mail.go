package domain

import (
	"github.com/google/uuid"
)

type Letter struct {
	ID       uuid.UUID
	Digest   string
	Sealed   []byte
	Attempts int
	Expired  bool
}

func FinalMail(attempts int) string {
	if attempts > 0 {
		return "unknown"
	}
	return "discarded"
}
