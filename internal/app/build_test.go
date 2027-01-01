package app

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
)

func TestStartFailsBeforeListen(t *testing.T) {
	if s, err := Start(t.Context(), config.Config{}); err == nil || s != nil {
		t.Fatal("started without configuration")
	}
	unused := bind(t)
	address := unused.Addr().String()
	unused.Close()
	cfg := config.Config{HTTPAddr: "127.0.0.1:0", DatabaseURL: "postgres://user:private@" + address + "/missing?sslmode=disable", MaxConnections: 1, StartTimeout: time.Second, ShutdownTimeout: time.Second, ProbeTimeout: time.Second}
	if s, err := Start(t.Context(), cfg); !errors.Is(err, db.ErrUnavailable) || s != nil || strings.Contains(err.Error(), "private") {
		t.Fatalf("unexpected database failure: %v", err)
	}
	cfg.DatabaseURL += "&connect_timeout=bad"
	if s, err := Start(t.Context(), cfg); !errors.Is(err, db.ErrConfig) || s != nil || strings.Contains(err.Error(), "private") {
		t.Fatalf("unexpected config failure: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Start(ctx, cfg); !errors.Is(err, context.Canceled) {
		t.Fatalf("startup cancellation: %v", err)
	}
}

func TestStartHonorsDatabaseDeadline(t *testing.T) {
	listener := bind(t)
	defer listener.Close()
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			defer conn.Close()
			conn.SetDeadline(time.Now().Add(3 * time.Second))
			_, _ = io.Copy(io.Discard, conn)
		}
	}()
	cfg := config.Config{HTTPAddr: "127.0.0.1:0", DatabaseURL: "postgres://tester@" + listener.Addr().String() + "/db?sslmode=disable", MaxConnections: 1, StartTimeout: 80 * time.Millisecond, ShutdownTimeout: time.Second, ProbeTimeout: time.Second}
	start := time.Now()
	if _, err := Start(t.Context(), cfg); !errors.Is(err, db.ErrUnavailable) || time.Since(start) > time.Second {
		t.Fatalf("startup stalled: %v (%s)", err, time.Since(start))
	}
}
