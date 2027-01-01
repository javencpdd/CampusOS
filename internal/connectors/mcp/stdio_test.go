package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const start = `{"jsonrpc":"2.0","id":"ready","method":"initialize","params":{"protocolVersion":"other","capabilities":{},"clientInfo":{"name":"fixture","version":"1"}}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
`

func TestFramesAndValidation(t *testing.T) {
	token := strings.Repeat("T", 45)
	for _, root := range []string{"https://site.example/path", "http://site.example", "https://site.example/?next=x", "https://site.example/#x"} {
		if _, err := New(root, token); err == nil {
			t.Fatal(root)
		}
	}
	if _, err := New("https://site.example", ""); err == nil {
		t.Fatal("accepted missing credential")
	}
	c, err := New("https://site.example/", token)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		setup, frame string
		code         int
	}{
		{"", `{`, -32700},
		{"", `[]`, -32600},
		{"", `{"jsonrpc":"2.0","id":null,"method":"initialize"}`, -32600},
		{"", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`, -32602},
		{"", `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`, -32002},
		{start, `{"jsonrpc":"2.0","id":"2","method":"initialize"}`, -32600},
		{start, `{"jsonrpc":"2.0","id":4,"method":"prompts/get"}`, -32601},
		{start, `{"jsonrpc":"2.0","id":4,"method":"tools/list","params":{"cursor":"bogus"}}`, -32602},
		{start, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"system.run","arguments":{}}}`, -32602},
		{start, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"campus.search","arguments":{"query":"关键字","endpoint":"changed"}}}`, -32602},
		{start, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"campus.open","arguments":{"source":{"kind":"document"}}}}`, -32602},
	} {
		var buf bytes.Buffer
		if err := c.Serve(t.Context(), strings.NewReader(tc.setup+tc.frame), &buf); err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
		if tc.setup != "" && (!strings.Contains(lines[0], Version) || len(lines) != 2) {
			t.Fatal("bad handshake", lines)
		}
		var r response
		if json.Unmarshal([]byte(lines[len(lines)-1]), &r) != nil || r.Error == nil || r.Error.Code != tc.code || strings.Contains(buf.String(), token) {
			t.Fatal(tc.frame, lines)
		}
	}
	if c.Serve(t.Context(), strings.NewReader(strings.Repeat("x", 65537)), io.Discard) == nil {
		t.Fatal("unbounded frame")
	}
}

func TestNoRedirectOrErrorDetail(t *testing.T) {
	var calls atomic.Int64
	token := strings.Repeat("X", 50)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer "+token || r.Header.Get("Cookie") != "" || r.URL.Path != "/api/machines/library/search" {
			t.Error("invalid request")
		}
		w.Header().Set("Location", "/unexpected")
		http.Error(w, "remote details", 307)
	}))
	defer site.Close()
	c, err := New(site.URL, token)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	frame := start + `{"jsonrpc":"2.0","id":"a","method":"tools/call","params":{"name":"campus.search","arguments":{"query":"你好"}}}`
	if err := c.Serve(t.Context(), strings.NewReader(frame), &out); err != nil || calls.Load() != 1 || !strings.Contains(out.String(), `"isError":true`) || strings.Contains(out.String(), "remote details") || strings.Contains(out.String(), token) {
		t.Fatal("unsafe provider error", err)
	}
}

func TestCancelPendingTool(t *testing.T) {
	active := make(chan struct{})
	canceled := make(chan struct{})
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(active)
		select {
		case <-r.Context().Done():
			close(canceled)
		case <-ctx.Done():
		}
	}))
	defer site.Close()
	c, err := New(site.URL, strings.Repeat("x", 40))
	if err != nil {
		t.Fatal(err)
	}
	reader, writer := io.Pipe()
	defer writer.Close()
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- c.Serve(ctx, reader, &out) }()
	fmt.Fprintln(writer, start+`{"jsonrpc":"2.0","id":"slow","method":"tools/list"}`)
	select {
	case <-active:
	case <-ctx.Done():
		t.Fatal("no request")
	}
	fmt.Fprintln(writer, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"slow"}}
{"jsonrpc":"2.0","id":3,"method":"ping"}`)
	writer.Close()
	select {
	case <-canceled:
	case <-ctx.Done():
		t.Fatal("request not canceled")
	}
	if err := <-done; err != nil || strings.Contains(out.String(), "slow") || strings.Count(out.String(), "\n") != 2 || !strings.Contains(out.String(), `"id":3`) {
		t.Fatal(err, out.String())
	}
}
