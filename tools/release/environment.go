package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type versions struct {
	Go       string `json:"go"`
	Node     string `json:"node"`
	PNPM     string `json:"pnpm"`
	Platform string `json:"platform"`
}

type builder struct {
	ctx     context.Context
	env     []string
	offline bool
}

func newBuilder(ctx context.Context, offline bool) builder {
	// No VITE_*, CAMPUSOS_*, PG*, signing variables or flags from a developer shell.
	env := []string{"GOENV=off", "GOWORK=off", "GOTOOLCHAIN=local", "CGO_ENABLED=0", "GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "LANG=C.UTF-8", "TZ=UTC", "SOURCE_DATE_EPOCH=0", "CI=true", "NPM_CONFIG_USERCONFIG=/dev/null"}
	for _, key := range []string{"HOME", "PATH", "GOCACHE", "GOMODCACHE", "GOPATH", "TMPDIR", "XDG_DATA_HOME", "XDG_CACHE_HOME", "PNPM_HOME"} {
		if value := os.Getenv(key); value != "" {
			env = append(env, key+"="+value)
		}
	}
	if offline {
		env = append(env, "GOPROXY=off")
	}
	return builder{ctx: ctx, env: env, offline: offline}
}

func (b builder) command(dir, name string, args ...string) *exec.Cmd {
	if name == "go" {
		name = filepath.Join(runtime.GOROOT(), "bin", "go")
	}
	cmd := exec.CommandContext(b.ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = b.env
	cmd.Stderr = os.Stderr
	return cmd
}

func (b builder) output(dir, name string, args ...string) (string, error) {
	raw, err := b.command(dir, name, args...).Output()
	if err != nil {
		return "", fmt.Errorf("%s failed: %w", name, err)
	}
	return strings.TrimSpace(string(raw)), nil
}

func (b builder) tools(root string) (versions, error) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return versions{}, errors.New("build on Linux amd64")
	}
	v := versions{Platform: "linux-amd64"}
	var err error
	if v.Go, err = b.output(root, "go", "env", "GOVERSION"); err != nil {
		return v, err
	}
	if v.Node, err = b.output(root, "node", "-v"); err != nil {
		return v, err
	}
	if v.PNPM, err = b.output(root, "pnpm", "--version"); err != nil {
		return v, err
	}
	if !strings.HasPrefix(v.Go, "go1.25.") || v.Node != "v22.22.2" || v.PNPM != "8.15.9" {
		return v, fmt.Errorf("use Go 1.25.x, Node 22.22.2 and pnpm 8.15.9 (found %s %s %s)", v.Go, v.Node, v.PNPM)
	}
	return v, nil
}
