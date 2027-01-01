package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"unicode/utf8"
)

type state uint8

const (
	initial state = iota
	starting
	ready
)

type stream struct {
	client   *Client
	state    state
	mu       sync.Mutex
	output   *json.Encoder
	writeErr error
	active   map[string]context.CancelFunc
	calls    sync.WaitGroup
}

// Serve reads bounded newline-delimited RPC frames. The reader remains
// available for ping/cancellation while remote calls are in flight. A
// clean EOF drains accepted calls, each bounded by its own HTTP deadline.
func (c *Client) Serve(ctx context.Context, input io.Reader, output io.Writer) error {
	s := stream{client: c, output: json.NewEncoder(output), active: map[string]context.CancelFunc{}}
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), 64<<10)
	for scanner.Scan() {
		if ctx.Err() != nil {
			break
		}
		s.receive(ctx, scanner.Bytes())
		s.mu.Lock()
		failed := s.writeErr != nil
		s.mu.Unlock()
		if failed {
			break
		}
	}
	s.calls.Wait()
	return errors.Join(scanner.Err(), s.writeErr, ctx.Err())
}

func (s *stream) write(r response) {
	if s.writeErr == nil {
		s.writeErr = s.output.Encode(r)
	}
}

func (s *stream) receive(ctx context.Context, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var r request
	if !utf8.Valid(data) || !json.Valid(data) {
		s.write(failure(nil, -32700, "Parse error"))
		return
	}
	if json.Unmarshal(data, &r) != nil || r.Version != "2.0" || r.Method == "" {
		s.write(failure(nil, -32600, "Invalid Request"))
		return
	}
	if len(r.ID) == 0 {
		switch r.Method {
		case "notifications/initialized":
			if s.state == starting && (len(r.Params) == 0 || object(r.Params)) {
				s.state = ready
			}
		case "notifications/cancelled":
			var params struct {
				ID json.RawMessage `json:"requestId"`
			}
			if json.Unmarshal(r.Params, &params) == nil {
				if key, ok := identifier(params.ID); ok && s.active[key] != nil {
					s.active[key]()
				}
			}
		}
		return
	}
	key, valid := identifier(r.ID)
	if !valid || s.active[key] != nil {
		s.write(failure(nil, -32600, "Invalid Request"))
		return
	}
	if len(r.Params) > 0 && !object(r.Params) {
		s.write(failure(r.ID, -32602, "Invalid params"))
		return
	}
	switch r.Method {
	case "ping":
		s.write(success(r.ID, struct{}{}))
	case "initialize":
		if s.state != initial {
			s.write(failure(r.ID, -32600, "Already initialized"))
			return
		}
		v, ok := initialize(r.Params)
		if !ok {
			s.write(failure(r.ID, -32602, "Invalid params"))
			return
		}
		s.state = starting
		s.write(success(r.ID, v))
	case "tools/list", "tools/call":
		if s.state != ready {
			s.write(failure(r.ID, -32002, "Server not initialized"))
			return
		}
		if len(s.active) >= 4 {
			s.write(failure(r.ID, -32000, "Server busy"))
			return
		}
		work, cancel := context.WithCancel(ctx)
		s.active[key] = cancel
		s.calls.Add(1)
		go s.work(work, key, r)
	default:
		s.write(failure(r.ID, -32601, "Method not found"))
	}
}

func (s *stream) work(ctx context.Context, key string, r request) {
	defer s.calls.Done()
	var reply response
	if r.Method == "tools/list" {
		var options struct {
			Meta   json.RawMessage `json:"_meta"`
			Cursor string          `json:"cursor"`
		}
		if len(r.Params) > 0 && (!decode(r.Params, &options) || options.Cursor != "") {
			reply = failure(r.ID, -32602, "Invalid params")
		} else if list, err := s.client.tools(ctx); err != nil {
			reply = failure(r.ID, -32603, "Tools unavailable")
		} else {
			reply = success(r.ID, list)
		}
	} else {
		value, err := s.client.invoke(ctx, r.Params)
		if errors.Is(err, errInvalid) {
			reply = failure(r.ID, -32602, "Invalid params")
		} else {
			reply = success(r.ID, toolResult(value, err))
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() == nil {
		s.write(reply)
	}
	s.active[key]()
	delete(s.active, key)
}
