// Package paging encodes stable keyset boundaries. A position is a hint,
// never an authorization token. Recheck scope on every request.
package paging

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Position struct {
	Time time.Time
	ID   uuid.UUID
}

const Size = 20

func Format(scope string, t time.Time, id uuid.UUID) string {
	var raw [40]byte
	digest := sha256.Sum256([]byte(scope))
	copy(raw[:16], digest[:16])
	binary.BigEndian.PutUint64(raw[16:24], uint64(t.UnixMicro()))
	copy(raw[24:], id[:])
	return base64.RawURLEncoding.EncodeToString(raw[:])
}

func Parse(scope, cursor string) (Position, error) {
	if cursor == "" {
		return Position{}, nil
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	invalid := errors.New("invalid list position")
	if err != nil || len(raw) != 40 {
		return Position{}, invalid
	}
	var p Position
	p.Time = time.UnixMicro(int64(binary.BigEndian.Uint64(raw[16:24]))).UTC()
	copy(p.ID[:], raw[24:])
	if p.Time.Year() < 1 || p.Time.Year() > 9999 || p.ID == uuid.Nil || Format(scope, p.Time, p.ID) != cursor {
		return Position{}, invalid
	}
	return p, nil
}
