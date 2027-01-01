package http_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/campusos/CampusOS/internal/connectors/api"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

func TestMCPExecutableUsesLivePermissions(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "campusos-mcp")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", exe, "../../../cmd/campusos-mcp").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	s, m := startMachine(t)
	owner := s.owner(t)
	c := response[knowledge.Reference](t, owner, "POST", collections, grouping("public"), 201)
	v := response[knowledge.Reference](t, owner, "POST", materials, release(c), 201)
	s.drainIndex(t)
	in := binding(t, owner, c)
	ref := response[api.Reference](t, owner, "PUT", bindings, in, 200)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	proc := exec.CommandContext(ctx, exe)
	proc.Env = []string{"CAMPUSOS_MCP_URL=" + s.root, "CAMPUSOS_MCP_TOKEN=" + m.key}
	var diagnostics bytes.Buffer
	proc.Stderr = &diagnostics
	input, err := proc.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := proc.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := proc.Start(); err != nil {
		t.Fatal(err)
	}
	stopped := false
	defer func() {
		if !stopped {
			cancel()
			_ = proc.Wait()
		}
	}()
	scan := bufio.NewScanner(output)
	rpc := func(id int, method, params string) []byte {
		t.Helper()
		if _, err := fmt.Fprintf(input, `{"jsonrpc":"2.0","id":%d,"method":%q,"params":%s}`+"\n", id, method, params); err != nil || !scan.Scan() {
			t.Fatal("missing reply", err, scan.Err())
		}
		var frame struct {
			ID      int
			JSONRPC string
			Result  json.RawMessage
		}
		if json.Unmarshal(scan.Bytes(), &frame) != nil || frame.JSONRPC != "2.0" || frame.ID != id || len(frame.Result) == 0 || bytes.Contains(scan.Bytes(), []byte(m.key)) {
			t.Fatal("invalid response", id)
		}
		return frame.Result
	}
	greeting := rpc(1, "initialize", `{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"library-test","version":"1"}}`)
	if !bytes.Contains(greeting, []byte(`"protocolVersion":"2025-11-25"`)) {
		t.Fatal("handshake")
	}
	if _, err := fmt.Fprintln(input, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); err != nil {
		t.Fatal(err)
	}
	list := rpc(2, "tools/list", "{}")
	if bytes.Contains(list, []byte("campus.open")) || !bytes.Contains(list, []byte("campus.search")) {
		t.Fatal("unexpected tool list")
	}
	search := rpc(3, "tools/call", `{"name":"campus.search","arguments":{"query":"开放时间"}}`)
	var result struct {
		Content []struct{ Text string }
		IsError bool
	}
	var hits api.Matches
	if json.Unmarshal(search, &result) != nil || result.IsError || len(result.Content) != 1 || json.Unmarshal([]byte(result.Content[0].Text), &hits) != nil ||
		len(hits.Items) != 1 || hits.Items[0].Source.ID != v.ID || bytes.Contains(search, []byte("自习室")) {
		t.Fatal("search failed")
	}
	citation, err := json.Marshal(hits.Items[0].Source)
	if err != nil {
		t.Fatal(err)
	}
	open := fmt.Sprintf(`{"name":"campus.open","arguments":{"source":%s}}`, citation)
	denied := func(raw []byte) {
		t.Helper()
		if !bytes.Contains(raw, []byte(`"isError":true`)) || bytes.Contains(raw, []byte("自习室")) {
			t.Fatal("expected tool refusal")
		}
	}
	denied(rpc(4, "tools/call", open))
	in.AllowRead = true
	in.Change = connectionChange(ref.Revision)
	ref = response[api.Reference](t, owner, "PUT", bindings, in, 200)
	if !bytes.Contains(rpc(5, "tools/list", "{}"), []byte("campus.open")) {
		t.Fatal("approval not reflected")
	}
	if !bytes.Contains(rpc(6, "tools/call", open), []byte("自习室")) {
		t.Fatal("open failed")
	}
	owner.request(t, "POST", bindings+"/"+ref.ID.String()+"/disable", connectionChange(ref.Revision), 200)
	denied(rpc(7, "tools/call", open))
	if err := input.Close(); err != nil {
		t.Fatal(err)
	}
	if scan.Scan() {
		t.Fatal("unsolicited output")
	}
	err = proc.Wait()
	stopped = true
	if err != nil || diagnostics.Len() != 0 || scan.Err() != nil {
		t.Fatal("noisy or failed stdio process", err)
	}
}
