package browser_test

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	pgxpool "github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/internal/platform/config"
)

// Keep machine and webhook credentials entirely outside the browser process.
// A separate client reads the same live approvals as an external consumer.
func connectorService(t *testing.T, cfg *config.Config, pool *pgxpool.Pool, spec string) func(string) {
	if filepath.ToSlash(spec) != "connectors/overview.spec.ts" {
		return func(string) {}
	}
	var count atomic.Int32
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/publication" || r.Header.Get("X-CampusOS-Signature") == "" {
			t.Error("unexpected webhook")
		}
		if count.Add(1) > 1 {
			t.Error("duplicate send on review")
		}
		io.Copy(io.Discard, r.Body)
		w.WriteHeader(503)
	}))
	t.Cleanup(receiver.Close)
	token := rand.Text() + rand.Text()
	t.Setenv("CAMPUSOS_MACHINE_TOKEN_PREVIEW", token)
	t.Setenv("CAMPUSOS_WEBHOOK_KEY_PREVIEW", rand.Text()+rand.Text())
	cfg.WebhookCatalog = fmt.Sprintf(`[{"id":"%s","label":"校务发布台","url":"%s/publication","credential":"PREVIEW","idempotent":false}]`, uuid.New(), receiver.URL)
	cfg.MachineCatalog = fmt.Sprintf(`[{"id":"%s","label":"图书馆助手","credential":"PREVIEW"}]`, uuid.New())
	return func(root string) {
		ctx, stop := context.WithTimeout(t.Context(), 60*time.Second)
		done := make(chan struct{})
		t.Cleanup(func() { stop(); <-done })
		go func() {
			defer close(done)
			ticker := time.NewTicker(150 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
				var ok bool
				if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT FROM connectors.bindings WHERE protocol='mcp' AND enabled)`).Scan(&ok); err != nil {
					return
				}
				if ok {
					break
				}
			}
			body := fmt.Sprintf(`{"query":"开放时间","requestId":"%s"}`, uuid.New())
			req, err := http.NewRequestWithContext(ctx, "POST", root+"/api/machines/library/search", strings.NewReader(body))
			if err != nil {
				t.Error(err)
				return
			}
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Error("machine lookup failed")
				return
			}
			res.Body.Close()
			if res.StatusCode != 200 {
				t.Error("machine lookup refused", res.StatusCode)
			}
		}()
	}
}
