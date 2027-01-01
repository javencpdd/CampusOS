package startup_test

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func observer(t *testing.T, url string) *pgx.Conn {
	t.Helper()
	c, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close(context.Background()) })
	return c
}

func checkReleased(t *testing.T, conn *pgx.Conn, addr string) {
	t.Helper()
	l, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	l.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	for {
		var count int
		err := conn.QueryRow(ctx, "SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND application_name='campusos' AND pid<>pg_backend_pid()").Scan(&count)
		if err != nil {
			t.Fatalf("database connections not released: %v", err)
		}
		if count == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func checkProbes(t *testing.T, addr string) {
	t.Helper()
	c := &http.Client{Timeout: 2 * time.Second}
	defer c.CloseIdleConnections()
	for _, path := range []string{"/livez", "/readyz"} {
		res, err := c.Get("http://" + addr + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 204 || res.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: %d", path, res.StatusCode)
		}
	}
}

func TestParentCancellationAndPortConflict(t *testing.T) {
	cfg, initPool := fixtures.Instance(t)
	initPool.Close()
	probe := observer(t, cfg.DatabaseURL)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s, err := app.Start(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	cfg.HTTPAddr = s.Addr().String()
	checkProbes(t, cfg.HTTPAddr)
	if duplicate, err := app.Start(ctx, cfg); err == nil {
		duplicate.Stop()
		t.Fatal("started on occupied port")
	}
	checkProbes(t, cfg.HTTPAddr)
	cancel()
	if err := s.Wait(); err != nil {
		t.Fatal(err)
	}
	checkReleased(t, probe, cfg.HTTPAddr)
}

func TestProcessStopsOnSignal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix signal delivery")
	}
	cfg, initPool := fixtures.Instance(t)
	initPool.Close()
	probe := observer(t, cfg.DatabaseURL)
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	bin := filepath.Join(t.TempDir(), "server")
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, "./cmd/server")
	build.Dir = "../../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, output)
	}
	cmd := exec.CommandContext(ctx, bin)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"CAMPUSOS_DATABASE_URL=" + cfg.DatabaseURL, "CAMPUSOS_HTTP_ADDR=" + cfg.HTTPAddr}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	deadline := time.AfterFunc(10*time.Second, func() { cmd.Process.Kill() })
	defer deadline.Stop()
	log := bufio.NewScanner(stderr)
	if !log.Scan() {
		t.Fatalf("missing listen address: %v", log.Err())
	}
	_, addr, ok := strings.Cut(log.Text(), "CampusOS listening on ")
	if !ok || !strings.HasPrefix(addr, "127.0.0.1:") {
		t.Fatal("unexpected startup log")
	}
	checkProbes(t, addr)
	if err = cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Wait(); err != nil {
		t.Fatalf("process failed: %v", err)
	}
	checkReleased(t, probe, addr)
	entries, err := os.ReadDir(cmd.Dir)
	if err != nil || len(entries) != 0 {
		t.Fatal("unexpected local state on startup")
	}
}
