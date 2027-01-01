package app

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func bind(t *testing.T) net.Listener {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestConcurrentStopAndCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var releases atomic.Int32
	s := serve(ctx, bind(t), &http.Server{}, time.Second, func() { releases.Add(1) })
	var group sync.WaitGroup
	for i := 0; i < 16; i++ {
		group.Go(func() {
			if err := s.Stop(); err != nil {
				t.Error(err)
			}
		})
	}
	cancel()
	group.Wait()
	if releases.Load() != 1 {
		t.Fatalf("releases=%d", releases.Load())
	}
	if err := s.Wait(); err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", s.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	l.Close()
}

func TestTimeoutForcesClientCancellation(t *testing.T) {
	started, cancelled, released := make(chan struct{}), make(chan struct{}), make(chan struct{})
	h := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
		close(cancelled)
	})}
	s := serve(t.Context(), bind(t), h, 35*time.Millisecond, func() { close(released) })
	go func() {
		client := http.Client{Timeout: 3 * time.Second}
		if res, err := client.Get("http://" + s.Addr().String()); err == nil {
			res.Body.Close()
		}
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("no active request")
	}
	for range 2 {
		if !errors.Is(s.Stop(), context.DeadlineExceeded) {
			t.Fatal("shutdown timeout not reported")
		}
	}
	for _, c := range []chan struct{}{cancelled, released} {
		select {
		case <-c:
		case <-time.After(time.Second):
			t.Fatal("resource not released")
		}
	}
}

func TestBoundedPoolShutdown(t *testing.T) {
	blocked := make(chan struct{})
	defer close(blocked)
	s := serve(t.Context(), bind(t), &http.Server{}, 20*time.Millisecond, func() { <-blocked })
	if err := s.Stop(); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("shutdown error = %v", err)
	}
}

func TestServeFailureClosesPool(t *testing.T) {
	l := bind(t)
	l.Close()
	var released atomic.Bool
	s := serve(t.Context(), l, &http.Server{}, time.Second, func() { released.Store(true) })
	if err := s.Wait(); !errors.Is(err, net.ErrClosed) || !released.Load() {
		t.Fatalf("served closed listener: %v", err)
	}
}
