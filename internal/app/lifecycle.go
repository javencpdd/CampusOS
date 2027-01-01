package app

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"
)

// Server has one shutdown owner. All waiters observe the same result after
// the done channel closes, even for concurrent signals, Stop and Serve errors.
type Server struct {
	addr net.Addr
	stop chan struct{}
	done chan struct{}
	once sync.Once
	err  error
}

func (s *Server) Addr() net.Addr { return s.addr }
func (s *Server) Wait() error    { <-s.done; return s.err }
func (s *Server) Stop() error {
	s.once.Do(func() { close(s.stop) })
	return s.Wait()
}

func serve(parent context.Context, ln net.Listener, h *http.Server, grace time.Duration, release func()) *Server {
	s := &Server{addr: ln.Addr(), stop: make(chan struct{}), done: make(chan struct{})}
	served := make(chan struct{})
	var serveErr error
	go func() {
		serveErr = h.Serve(ln)
		close(served)
	}()
	go func() {
		defer close(s.done)
		select {
		case <-parent.Done():
		case <-s.stop:
		case <-served:
		}
		ctx, cancel := context.WithTimeout(context.Background(), grace)
		defer cancel()
		shutdownErr := h.Shutdown(ctx)
		if shutdownErr != nil {
			// Shutdown times out without cancelling handler contexts. Force-close
			// sockets so database operations observe request cancellation.
			_ = h.Close()
		}
		<-served
		if errors.Is(serveErr, http.ErrServerClosed) {
			serveErr = nil
		}
		s.err = errors.Join(serveErr, shutdownErr)
		released := make(chan struct{})
		go func() { release(); close(released) }()
		select {
		case <-released:
		case <-ctx.Done():
			if shutdownErr == nil {
				s.err = errors.Join(s.err, ctx.Err())
			}
		}
	}()
	return s
}
