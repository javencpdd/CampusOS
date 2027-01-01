package http_test

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestMemberExecutionEndpointsRetiredForEveryPrincipal(t *testing.T) {
	s, machine := startMachine(t)
	owner, member := s.owner(t), s.signedIn(t, s.data.Reader)
	old := uuid.NewString()
	s.exec(t, `INSERT INTO knowledge.answer_permits(id,user_id,session_id,actor_revision,content_digest,target_id,target_digest,policy_revision)
    SELECT $1,account_id,id,revision,decode(repeat('01',32),'hex'),'retired',repeat('a',64),1 FROM identity.sessions
    WHERE account_id=$2 AND revoked_at IS NULL LIMIT 1`, old, s.data.Reader.Account.ID)
	for _, route := range []string{
		"GET /api/extensions", "PUT /api/extensions/consent", "POST /api/extensions/previews",
		"GET /api/extensions/previews/" + old, "GET /api/extensions/previews/" + old + "/content",
		"GET /api/extensions/previews/" + old + "/program", "POST /api/extensions/previews/" + old + "/renew",
		"POST /api/extensions/transform", "GET /api/inference",
		"POST /api/knowledge/answers/preview", "GET /api/knowledge/answers/permits",
		"POST /api/knowledge/answers/permits", "POST /api/knowledge/answers/permits/" + old + "/generate",
		"POST /api/knowledge/answers/permits/" + old + "/revoke", "GET /extension-frame", "GET /extensions",
	} {
		method, path, _ := strings.Cut(route, " ")
		for name, client := range map[string]*http.Client{"guest": http.DefaultClient, "machine": http.DefaultClient, "user": member.client, "admin": owner.client} {
			req, err := http.NewRequestWithContext(t.Context(), method, s.root+path, strings.NewReader("{}"))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			if name == "machine" {
				req.Header.Set("Authorization", "Bearer "+machine.key)
			}
			res, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(res.Body)
			res.Body.Close()
			if err != nil || res.StatusCode != 404 || bytes.Contains(body, []byte("<html")) || bytes.Contains(body, []byte(old)) {
				t.Fatalf("%s %s: %d %v", name, route, res.StatusCode, err)
			}
		}
	}
	var intact bool
	if err := s.pool.QueryRow(t.Context(), `SELECT (SELECT count(*)=1 FROM knowledge.answer_permits WHERE id=$1 AND consumed_at IS NULL AND revoked_at IS NULL)
    AND NOT EXISTS(SELECT FROM inference.runs) AND NOT EXISTS(SELECT FROM extensions.consents)`, old).Scan(&intact); err != nil || !intact {
		t.Fatal("retired request mutated user state", err)
	}
}
