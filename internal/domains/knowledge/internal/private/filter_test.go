package private

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
)

func TestCandidateMatchesUnicodeSubstrings(t *testing.T) {
	x := New()
	owner := uuid.New()
	c := api.DocumentChoice{ID: uuid.New(), Revision: 1, DocumentRevision: 2, Mode: "text"}
	for _, raw := range []string{"课程表 ÉCOLE 好📜🦊", "  Title\tFirst  \n   Second  İKX", "ab", "项目 测试 123", "A" + strings.Repeat("💬", 63)} {
		x.Put(owner, c, "标题", raw)
		text := []rune(domain.Normalize(raw))
		for a := range text {
			for b := a + 2; b <= len(text); b++ {
				q := string(text[a:b])
				if maybe, ok := x.Candidate(owner, c, q); !maybe || !ok {
					t.Fatalf("false negative %q", q)
				}
			}
		}
		if maybe, ok := x.Candidate(owner, c, "标题"); !maybe || !ok {
			t.Fatal("missing title")
		}
	}
}

func TestIsolationEvictionAndShutdown(t *testing.T) {
	now := time.Now()
	x := New()
	x.now = func() time.Time { return now }
	owner := uuid.New()
	c := api.DocumentChoice{ID: uuid.New(), Revision: 1, DocumentRevision: 2, Mode: "title"}
	miss := func(who uuid.UUID, choice api.DocumentChoice) {
		t.Helper()
		if maybe, ok := x.Candidate(who, choice, "unseen"); !maybe || ok {
			t.Fatal("expected fresh source read", choice)
		}
	}
	miss(owner, c)
	x.Put(owner, c, "a", "")
	if maybe, ok := x.Candidate(owner, c, "unseen"); maybe || !ok {
		t.Fatal("empty filter did not reject")
	}
	miss(uuid.New(), c)
	changed := c
	changed.Revision++
	miss(owner, changed)
	changed = c
	changed.DocumentRevision++
	miss(owner, changed)
	changed = c
	changed.Mode = "text"
	miss(owner, changed)
	now = now.Add(lifetime)
	miss(owner, c)
	x.sweep()
	if len(x.entries) != 0 {
		t.Fatal("expired entry retained")
	}
	x.Put(owner, c, "a", "")
	for range capacity {
		now = now.Add(time.Second)
		x.Put(owner, api.DocumentChoice{ID: uuid.New()}, "a", "")
	}
	miss(owner, c)
	if len(x.entries) != capacity {
		t.Fatal("capacity")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	x.Run(ctx)
	if len(x.entries) > 0 {
		t.Fatal("retained entries on stop")
	}
}

func TestConcurrentReadersAndEviction(t *testing.T) {
	x := New()
	owner := uuid.New()
	c := api.DocumentChoice{ID: uuid.New(), Revision: 1, DocumentRevision: 2, Mode: "text"}
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 32 {
				x.Put(owner, c, "标题", "演示文本")
				if maybe, _ := x.Candidate(owner, c, "文本"); !maybe {
					t.Error("false negative")
				}
				x.Forget(c.ID)
				x.sweep()
			}
		}()
	}
	wg.Wait()
}
