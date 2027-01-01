package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Exercise the published wire samples, including optional authentication,
// without allowing a documentation change to trigger an external request.
func TestDocumentedExchange(t *testing.T) {
	read := func(name string) []byte {
		t.Helper()
		data, err := os.ReadFile("../../../../../contracts/inference/admin/" + name + ".example.json")
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	requestData, reply := read("request"), read("response")
	var sample request
	if err := json.Unmarshal(requestData, &sample); err != nil || len(sample.Messages) != 1 {
		t.Fatal("invalid published request", err)
	}
	var expected bytes.Buffer
	if err := json.Compact(&expected, requestData); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || !bytes.Equal(body, expected.Bytes()) || r.Method != "POST" || r.URL.Path != "/chat" || r.Header.Get("Authorization") != "Bearer sample-only" {
			t.Error("request differs from published contract")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(reply)
	}))
	defer server.Close()
	raw := string(read("catalog"))
	if _, err := New(raw, func(string) (string, bool) { return "", false }); err != nil {
		t.Fatal(err)
	}
	c, err := New(strings.ReplaceAll(raw, "https://campus.example", server.URL), func(k string) (string, bool) { return "sample-only", k == "CAMPUSOS_MODEL_TOKEN_CHAT" })
	if err != nil || len(c.entries) != 1 || c.entries[0].url != server.URL+"/chat" {
		t.Fatal("unexpected example target", err)
	}
	target := c.Targets()[0]
	data, err := c.Encode(target, sample.Messages[0].Content, sample.MaxTokens)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	text, err := c.Send(ctx, uuid.New(), target, data)
	if err != nil || text != "周末暂定上午九点开放。" {
		t.Fatal("example response refused", err)
	}
}
