// Package app wires one application instance. Construction failures release
// resources in reverse order before returning to the command.
package app

import (
	"context"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/platform/config"
)

// Start owns the listener, pool and goroutines until Wait returns. Cancel the
// parent or call Stop to drain a running instance.
func Start(parent context.Context, cfg config.Config) (*Server, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(parent, cfg.StartTimeout)
	defer cancel()
	pool, err := bootstrap.OpenWriter(ctx, cfg)
	if err != nil {
		return nil, err
	}
	handler, err := modules(ctx, cfg, pool)
	if err != nil {
		pool.Close()
		return nil, err
	}
	var lc net.ListenConfig
	listener, err := lc.Listen(ctx, "tcp", cfg.HTTPAddr)
	if err != nil {
		pool.Close()
		return nil, err
	}
	if err = ctx.Err(); err != nil {
		listener.Close()
		pool.Close()
		return nil, err
	}
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10,
	}
	// Background work is tied to the running instance, never its startup
	// deadline. Wait for transaction rollback before closing the pool.
	workers, stop := context.WithCancel(parent)
	var group sync.WaitGroup
	if !cfg.DisableWorkers {
		for _, work := range handler.workers {
			group.Go(func() { work(workers) })
		}
	}
	return serve(parent, listener, server, cfg.ShutdownTimeout, func() {
		stop()
		group.Wait()
		pool.Close()
	}), nil
}
