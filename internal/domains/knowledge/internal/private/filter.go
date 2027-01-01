// Package private stores a bounded set of process-local candidate filters.
// No file content, query text or filter seed is written to persistent storage.
// Filter hits always need a fresh authorized read and a literal comparison.
package private

import (
	"context"
	"hash/maphash"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
)

const (
	capacity = 256
	lifetime = 15 * time.Minute
	words    = 4096
)

type filter struct {
	owner  uuid.UUID
	choice api.DocumentChoice
	until  time.Time
	seed   maphash.Seed
	bits   [words]uint64
}

type Index struct {
	mu      sync.RWMutex
	now     func() time.Time
	entries map[uuid.UUID]*filter
}

func New() *Index { return &Index{now: time.Now, entries: make(map[uuid.UUID]*filter)} }

func visit(value string, seed maphash.Seed, check func(int, uint64) bool) bool {
	pair := func(begin, end int) bool {
		h := maphash.String(seed, value[begin:end])
		return check(int((h>>6)%words), 1<<(h%64))
	}
	first, second := -1, -1
	for end := range value {
		if first >= 0 && !pair(first, end) {
			return false
		}
		first, second = second, end
	}
	return first < 0 || pair(first, len(value))
}

func (i *Index) Put(owner uuid.UUID, c api.DocumentChoice, title, body string) {
	f := &filter{owner: owner, choice: c, until: i.now().Add(lifetime), seed: maphash.MakeSeed()}
	for _, s := range []string{title, body} {
		visit(domain.Normalize(s), f.seed, func(word int, mask uint64) bool {
			f.bits[word] |= mask
			return true
		})
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if len(i.entries) >= capacity && i.entries[c.ID] == nil {
		var oldest *filter
		for _, v := range i.entries {
			if oldest == nil || v.until.Before(oldest.until) {
				oldest = v
			}
		}
		delete(i.entries, oldest.choice.ID)
	}
	i.entries[c.ID] = f
}

// A miss, expiration, or different consent generation must read from source.
// A definite negative skips the file. No positive ever supplies a result.
func (i *Index) Candidate(owner uuid.UUID, c api.DocumentChoice, q string) (maybe, cached bool) {
	i.mu.RLock()
	f := i.entries[c.ID]
	i.mu.RUnlock()
	if f == nil || f.owner != owner || f.choice != c || !f.until.After(i.now()) {
		return true, false
	}
	return visit(domain.Normalize(q), f.seed, func(word int, mask uint64) bool { return f.bits[word]&mask != 0 }), true
}

func (i *Index) Forget(id uuid.UUID) {
	i.mu.Lock()
	delete(i.entries, id)
	i.mu.Unlock()
}

func (i *Index) sweep() {
	i.mu.Lock()
	defer i.mu.Unlock()
	now := i.now()
	for id, f := range i.entries {
		if !f.until.After(now) {
			delete(i.entries, id)
		}
	}
}

func (i *Index) Run(ctx context.Context) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			i.mu.Lock()
			clear(i.entries)
			i.mu.Unlock()
			return
		case <-tick.C:
			i.sweep()
		}
	}
}
