package performance

import (
	"encoding/json"
	"testing"
	"time"

	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/platform/config"
)

type SearchCase struct {
	Name  string
	Input knowledge.Search
	Rows  int
}

// RunSearch measures the public route including the live join back to
// authoritative sources. Validation and fixture creation are outside timing.
func RunSearch(t testing.TB, cfg config.Config, cases []SearchCase) {
	t.Helper()
	cfg.DisableWorkers = true
	request := requests(t, cfg)
	for _, c := range cases {
		sample(t, c.Name, func() time.Duration {
			raw, duration := request("/api/public/knowledge/search", c.Input, 200)
			var page knowledge.Results
			if json.Unmarshal(raw, &page) != nil || page.Items == nil || len(page.Items) != c.Rows {
				t.Fatalf("unexpected %s page size=%d", c.Name, len(page.Items))
			}
			return duration
		})
	}
}
