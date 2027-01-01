package provider

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
)

const response = `{"choices":[{"message":{"role":"assistant","content":"看这里 [1]"},"finish_reason":"stop"}]}`

func TestBoundedSingleExchange(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		code int
		data string
		want error
	}{
		{"reply", 200, response, nil},
		{"redirect", 307, response, api.ErrProvider},
		{"refused", 403, "do not leak response", api.ErrProvider},
		{"unknown", 503, response, api.ErrUnknown},
		{"bytes", 200, strings.Repeat("a", 128<<10+1), api.ErrUnknown},
		{"length", 200, strings.Replace(response, "stop", "length", 1), api.ErrUnknown},
		{"function", 200, strings.Replace(response, `"role"`, `"tool_calls":[{}],"role"`, 1), api.ErrUnknown},
		{"metadata", 200, strings.Replace(response, `"choices"`, `"id":"abc","usage":{"total_tokens":45},"choices"`, 1), nil},
		{"duplicate", 200, strings.Replace(response, `"content"`, `"content":"ignored","content"`, 1), api.ErrUnknown},
		{"duplicate escape", 200, strings.Replace(response, `"role"`, `"r\u006fle":"other","role"`, 1), api.ErrUnknown},
		{"duplicate finish", 200, strings.Replace(response, `"finish_reason"`, `"finish_reason":"length","finish_reason"`, 1), api.ErrUnknown},
		{"ambiguous tool", 200, strings.Replace(response, `"role"`, `"tool_calls":[{}],"tool_calls":[],"role"`, 1), api.ErrUnknown},
		{"case alias", 200, strings.Replace(response, `"role"`, `"Role"`, 1), api.ErrUnknown},
		{"depth", 200, strings.Replace(response, `"choices"`, `"extra":`+strings.Repeat("[", 20)+"0"+strings.Repeat("]", 20)+`,"choices"`, 1), api.ErrUnknown},
		{"bidi override", 200, strings.Replace(response, "看这里", `\u202e`, 1), api.ErrUnknown},
		{"device marker", 200, strings.Replace(response, "看这里", "coSd1_placeholder", 1), api.ErrUnknown},
		{"invalid", 200, response + "{}", api.ErrUnknown},
		{"echoed secret", 200, strings.Replace(response, "看这里", "test-only", 1), api.ErrUnknown},
		{"empty", 200, `{"choices":[]}`, api.ErrUnknown},
	} {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int32
			id := uuid.New()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				raw, _ := io.ReadAll(r.Body)
				if r.URL.Path != "/chat" || r.Method != "POST" || r.Header.Get("Authorization") != "Bearer test-only" ||
					r.Header.Get("Idempotency-Key") != id.String() || r.Header.Get("X-Request-ID") != id.String() ||
					string(raw) != "test payload" || r.Header.Get("Cookie") != "" {
					t.Error("unexpected request")
				}
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("Location", "/other")
				w.WriteHeader(test.code)
				_, _ = io.WriteString(w, test.data)
			}))
			defer server.Close()
			c, err := New(strings.Replace(example, "https://campus.example", server.URL, 1), func(string) (string, bool) { return "test-only", true })
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			target := c.Targets()[0]
			text, err := c.Send(ctx, id, target, []byte("test payload"))
			if err != test.want || err == nil && text != "看这里 [1]" || err != nil && text != "" || calls.Load() != 1 {
				t.Fatal(err, calls.Load())
			}
			target.Digest = ""
			if _, err := c.Send(ctx, id, target, nil); err != api.ErrUnavailable || calls.Load() != 1 {
				t.Fatal("stale catalog")
			}
		})
	}
}
