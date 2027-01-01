package browser_test

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/campusos/CampusOS/internal/platform/config"
)

// Only the temporary test gateway can deliver these test letters.
// Its private mailbox is read by the test runner, not the web application.
func testMailbox(t *testing.T, cfg *config.Config, spec string) string {
	switch filepath.ToSlash(spec) {
	case "identity/registration-email.spec.ts", "identity/recovery.spec.ts":
	default:
		return ""
	}
	token := rand.Text() + rand.Text()
	key := make([]byte, 32)
	rand.Read(key)
	t.Setenv("CAMPUSOS_MAIL_TOKEN_CHROME", token)
	t.Setenv("CAMPUSOS_MAIL_SEAL_CHROME", base64.RawURLEncoding.EncodeToString(key))
	inbox := make(chan string, 3)
	path := "/fixture/" + rand.Text()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch {
		case r.Method == "HEAD" && r.URL.Path == "/mail" && r.Header.Get("Authorization") == "Bearer "+token:
			w.WriteHeader(204)
		case r.Method == "GET" && r.URL.Path == path:
			select {
			case next := <-inbox:
				fmt.Fprint(w, next)
			case <-time.After(8 * time.Second):
				w.WriteHeader(504)
			case <-r.Context().Done():
			}
		case r.Method == "POST" && r.URL.Path == "/mail" && r.Header.Get("Authorization") == "Bearer "+token:
			var msg struct{ To, Text string }
			if json.NewDecoder(r.Body).Decode(&msg) != nil || msg.To != "reader@example.test" {
				t.Error("wrong test mail")
				w.WriteHeader(400)
				return
			}
			parts := strings.Split(msg.Text, "\n\n")
			if len(parts) != 3 || len(parts[1]) != 43 {
				t.Error("invalid mail template")
				w.WriteHeader(400)
				return
			}
			select {
			case inbox <- parts[1]:
				w.WriteHeader(202)
			default:
				t.Error("unexpected mail volume")
				w.WriteHeader(503)
			}
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(server.Close)
	cfg.MailRelay = fmt.Sprintf(`{"url":"%s/mail","credential":"CHROME","key":"CHROME","idempotent":true}`, server.URL)
	return server.URL + path
}
