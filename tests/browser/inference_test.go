package browser_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func managedProvider(t *testing.T, c *config.Config, spec string) {
	if spec == "inference/missing.spec.ts" {
		c.ModelCatalog = strings.Replace(fixtures.ModelCatalog("https://models.example.invalid/chat"), `"protocol"`, `"credential":"NOT_IN_BROWSER_TESTS","protocol"`, 1)
		return
	}
	if spec != "inference/management.spec.ts" {
		return
	}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		var input struct {
			Model    string
			Messages []struct{ Role, Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || len(input.Messages) != 1 || input.Model != "edition-two" ||
			input.Messages[0].Role != "user" || input.Messages[0].Content != "请草拟开学通知" || r.Header.Get("Cookie") != "" {
			t.Error("invalid external trial")
		}
		if n == 2 {
			w.WriteHeader(503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"<em>开学通知</em>"},"finish_reason":"stop"}]}`)
	}))
	c.ModelCatalog = fixtures.ModelCatalog(server.URL + "/internal-test-only")
	t.Cleanup(func() {
		server.Close()
		if calls.Load() != 2 {
			t.Errorf("expected exactly two confirmed requests, got %d", calls.Load())
		}
	})
}
