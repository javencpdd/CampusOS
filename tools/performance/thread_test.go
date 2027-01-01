// Package performance runs reproducible experiments, never against a user instance.
package performance_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"os"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

type result struct {
	id  string
	us  int64
	err error
}

func readOnce(client *http.Client, url, title string) result {
	start := time.Now()
	resp, err := client.Get(url)
	if err != nil {
		return result{err: err}
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	elapsed := time.Since(start)
	if err != nil || resp.StatusCode != 200 || !bytes.Contains(data, []byte(title)) {
		return result{err: fmt.Errorf("expected a visible thread, status %d", resp.StatusCode)}
	}
	return result{id: resp.Header.Get("X-Request-ID"), us: elapsed.Microseconds()}
}

// Each worker issues one request at a time, sharing a single authenticated
// session. The wall clock includes transfer and excludes response validation.
func collect(t *testing.T, client *http.Client, url string, concurrency, each int) map[string]int64 {
	t.Helper()
	var workers sync.WaitGroup
	responses := make(chan result, concurrency*each)
	for range concurrency {
		workers.Go(func() {
			for range each {
				responses <- readOnce(client, url, "周末校园旧书交换会")
			}
		})
	}
	workers.Wait()
	close(responses)
	samples := map[string]int64{}
	for r := range responses {
		if r.err != nil {
			t.Fatal(r.err)
		}
		if _, ok := samples[r.id]; ok || r.id == "" {
			t.Fatal("missing or duplicate request ID")
		}
		samples[r.id] = r.us
	}
	return samples
}

type recorded struct {
	ID      string `json:"request_id"`
	Op      string `json:"operation"`
	Status  int    `json:"status"`
	Count   int    `json:"sql_count"`
	SQL     int64  `json:"sql_us"`
	Handler int64  `json:"duration_us"`
}

func percentile(sample []int64, p int) int64 {
	slices.Sort(sample)
	return sample[(p*len(sample)+99)/100-1]
}

func summarize(t *testing.T, log *bytes.Buffer, samples map[string]int64) {
	t.Helper()
	decoder := json.NewDecoder(log)
	var network, server, sql []int64
	counts := map[int]int{}
	for decoder.More() {
		var row recorded
		if err := decoder.Decode(&row); err != nil {
			t.Fatal(err)
		}
		elapsed, ok := samples[row.ID]
		if !ok {
			continue
		}
		if row.Op != "community.getThread" || row.Status != 200 || row.Count == 0 {
			t.Fatal("bad trace")
		}
		network = append(network, elapsed)
		server = append(server, row.Handler)
		sql = append(sql, row.SQL)
		counts[row.Count]++
		delete(samples, row.ID)
	}
	if len(samples) != 0 {
		t.Fatal("unmatched request IDs")
	}
	t.Logf("samples=%d sql_count=%v", len(network), counts)
	for _, item := range []struct {
		name   string
		values []int64
	}{{"http", network}, {"handler", server}, {"sql", sql}} {
		t.Logf("%s_us p50=%d p95=%d", item.name, percentile(item.values, 50), percentile(item.values, 95))
	}
}

func TestThreadBaseline(t *testing.T) {
	if os.Getenv("CAMPUSOS_PERFORMANCE") != "1" {
		t.Skip("use make modular-performance")
	}
	cfg, pool := fixtures.Instance(t)
	site, err := fixtures.Seed(t.Context(), db.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	var version string
	if err = pool.QueryRow(t.Context(), "show server_version").Scan(&version); err != nil {
		t.Fatal(err)
	}
	old := slog.Default()
	defer slog.SetDefault(old)
	var log bytes.Buffer
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	srv, err := app.Start(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 10 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 4}}
	defer client.CloseIdleConnections()
	base := "http://" + srv.Addr().String()
	credentials, _ := json.Marshal(map[string]string{"login": site.Reader.Login, "password": site.Reader.Password})
	resp, err := client.Post(base+"/api/session", "application/json", bytes.NewReader(credentials))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("sign-in status %d", resp.StatusCode)
	}
	url := base + "/api/threads/" + site.Shared.ID.String()
	const concurrency = 4
	t.Logf("%s %s/%s GOMAXPROCS=%d PostgreSQL=%s pool=%d workers=%d warmup=40", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0), version, cfg.MaxConnections, concurrency)
	collect(t, client, url, concurrency, 10)
	samples := collect(t, client, url, concurrency, 100)
	if err := srv.Stop(); err != nil {
		t.Fatal(err)
	}
	summarize(t, &log, samples)
}
