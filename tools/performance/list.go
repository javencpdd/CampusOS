// Package performance measures end-to-end requests against disposable fixtures.
package performance

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/tests/fixtures"
)

type PageCase struct {
	Name, Query string
	Rows        int
}

func sample(t testing.TB, name string, action func() time.Duration) {
	t.Helper()
	const warmup = 10
	const count = 100
	for range warmup {
		action()
	}
	values := make([]int64, count)
	for i := range values {
		values[i] = action().Microseconds()
	}
	slices.Sort(values)
	t.Logf("request=%s samples=%d p50_us=%d p95_us=%d", name, count, values[49], values[94])
}

// RunPages compares the deployed handler with the same cases used for EXPLAIN.
// Serial requests reuse an authenticated HTTP connection. Count transfer time,
// excluding JSON assertion work and the setup login.
func RunPages(t testing.TB, cfg config.Config, v fixtures.Campus, cases []PageCase) {
	t.Helper()
	request := requests(t, cfg)
	request("/api/session", map[string]string{"login": v.Reader.Login, "password": v.Reader.Password}, 200)
	for _, c := range cases {
		sample(t, c.Name, func() time.Duration {
			raw, d := request("/api/threads?"+c.Query, nil, 200)
			var page api.ThreadPage
			if json.Unmarshal(raw, &page) != nil || page.Items == nil || len(page.Items) != c.Rows {
				t.Fatalf("%s page size=%d", c.Name, len(page.Items))
			}
			return d
		})
	}
	sample(t, "publish", func() time.Duration {
		in := api.NewThread{CommandID: uuid.New(), Title: "活动", Body: "校园交流", BoardID: v.Board.ID, Visibility: api.Members}
		raw, d := request("/api/threads", in, 201)
		var ref api.Reference
		if json.Unmarshal(raw, &ref) != nil || ref.ID == uuid.Nil || ref.Revision != 1 {
			t.Fatal("bad write response")
		}
		return d
	})
}

func requests(t testing.TB, cfg config.Config) func(string, any, int) ([]byte, time.Duration) {
	t.Helper()
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	service, err := app.Start(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := service.Stop(); err != nil {
			t.Error(err)
		}
	})
	jar, _ := cookiejar.New(nil)
	client := http.Client{Jar: jar, Timeout: 10 * time.Second}
	t.Cleanup(client.CloseIdleConnections)
	base := "http://" + service.Addr().String()
	request := func(path string, body any, status int) ([]byte, time.Duration) {
		t.Helper()
		var req *http.Request
		var err error
		if body == nil {
			req, err = http.NewRequestWithContext(t.Context(), "GET", base+path, nil)
		} else {
			data, e := json.Marshal(body)
			if e != nil {
				t.Fatal(e)
			}
			req, err = http.NewRequestWithContext(t.Context(), "POST", base+path, bytes.NewReader(data))
		}
		if err != nil {
			t.Fatal(err)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		start := time.Now()
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(res.Body)
		elapsed := time.Since(start)
		res.Body.Close()
		if err != nil || res.StatusCode != status || res.Header.Get("X-Request-ID") == "" {
			t.Fatalf("got status=%d, error=%v", res.StatusCode, err)
		}
		return data, elapsed
	}
	return request
}
