package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

const (
	Materials = "material"
	Threads   = "thread"
	BatchSize = 32
)

type Source struct {
	Reference           api.Reference
	Scope               api.Reference
	Time                time.Time
	Title, Origin, Body string
}

type Run struct {
	api.Progress
	Scope, Last uuid.UUID
}

func Normalize(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// PostgreSQL array containment is a candidate filter. Two Unicode scalar
// values fit in 42 bits. Pairs are reversible and never used for secrets.
// The reader must repeat a literal match against the authorized source.
func Terms(fields ...string) []int64 {
	pairs := make([]int64, 0)
	for _, field := range fields {
		var previous int64 = -1
		for _, r := range Normalize(field) {
			if previous >= 0 {
				pairs = append(pairs, previous<<21|int64(r))
			}
			previous = int64(r)
		}
	}
	slices.Sort(pairs)
	return slices.Compact(pairs)
}
