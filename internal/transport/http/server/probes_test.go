package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProbes(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		status       int
		slow         bool
	}{
		{"GET", "/livez", 204, false},
		{"GET", "/readyz", 503, false},
		{"GET", "/readyz", 503, true},
		{"POST", "/readyz", 405, false},
		{"GET", "/other", 404, false},
	} {
		mux := http.NewServeMux()
		called := false
		Probes(mux, 5*time.Millisecond, func(ctx context.Context) error {
			called = true
			if tc.slow {
				<-ctx.Done()
				return ctx.Err()
			}
			return errors.New("private connection detail")
		})
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest(tc.method, tc.path, nil))
		if rr.Code != tc.status || strings.Contains(rr.Body.String(), "private") || called != (tc.status == 503) {
			t.Errorf("%s %s: status %d called %t body %q", tc.method, tc.path, rr.Code, called, rr.Body)
		}
	}
}
