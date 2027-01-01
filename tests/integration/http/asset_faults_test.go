package http_test

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/platform/config"
)

func (s instance) waitObject(t *testing.T, id uuid.UUID, state string) {
	t.Helper()
	var got string
	for deadline := time.Now().Add(8 * time.Second); time.Now().Before(deadline); {
		if err := s.pool.QueryRow(t.Context(), "SELECT state FROM assets.objects WHERE id=$1", id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got == state {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("expected %s got %s", state, got)
}

func TestAssetsInterruptedAndRevoked(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, func(c *config.Config) { pause(c); c.MaxConnections = 1 })
	b := s.signedIn(t, s.data.Author)
	raw := []byte("a longer file body")
	for _, disconnect := range []bool{true, false} {
		in := fileInput("notes.txt", raw)
		id := response[api.Version](t, b, "POST", reserve, in, 201).ID
		r, w := io.Pipe()
		t.Cleanup(func() { r.Close(); w.Close() })
		req, err := http.NewRequestWithContext(t.Context(), "PUT", b.root+filePath(id), r)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/octet-stream")
		req.ContentLength = in.Size
		done := make(chan int, 1)
		go func() {
			res, err := b.client.Do(req)
			if err != nil {
				done <- 0
				return
			}
			res.Body.Close()
			done <- res.StatusCode
		}()
		if _, err = w.Write(raw[:2]); err != nil {
			t.Fatal(err)
		}
		s.waitObject(t, id, "writing")
		// The application's only DB connection must be free here.
		b.usage(t, in.Size, 0)
		b.upload(t, id, raw, 409)
		if disconnect {
			_ = w.CloseWithError(errors.New("interrupted"))
			if got := <-done; got != 0 {
				t.Fatalf("interruption status %d", got)
			}
		} else {
			b.request(t, "DELETE", "/api/session", nil, 204)
			if _, err = w.Write(raw[2:]); err != nil {
				t.Fatal(err)
			}
			w.Close()
			if got := <-done; got != 401 {
				t.Fatalf("revoked upload %d", got)
			}
			b = s.signedIn(t, s.data.Author)
		}
		s.waitObject(t, id, "gone")
		b.usage(t, 0, 0)
		b.request(t, "GET", filePath(id), nil, 404)
	}
}

func TestAssetsConfirmationFailureAndDigestMismatch(t *testing.T) {
	t.Parallel()
	var dir string
	s := startConfigured(t, func(c *config.Config) { pause(c); dir = c.DataDir })
	b := s.signedIn(t, s.data.Author)
	data := []byte("notes")
	path := func(id uuid.UUID) string { return filepath.Join(dir, "objects", id.String()[:2], id.String()) }
	for _, tc := range []struct {
		name string
		raw  string
	}{{"a.txt", "wrong"}, {"b.txt", "n"}, {"c.pdf", "notes"}} {
		v := response[api.Version](t, b, "POST", reserve, fileInput(tc.name, data), 201)
		b.upload(t, v.ID, []byte(tc.raw), 400)
		b.usage(t, 0, 0)
		if _, err := os.Stat(path(v.ID) + ".part"); !os.IsNotExist(err) {
			t.Fatal("staged data retained")
		}
	}
	s.exec(t, "ALTER TABLE events.outbox ADD CONSTRAINT reject_confirmation CHECK (name<>'assets.object.confirmed')")
	v := response[api.Version](t, b, "POST", reserve, fileInput("a.txt", data), 201)
	b.upload(t, v.ID, data, 503)
	b.usage(t, 0, 0)
	if _, err := os.Stat(path(v.ID) + ".bin"); !os.IsNotExist(err) {
		t.Fatal("unconfirmed original retained")
	}
	s.exec(t, "ALTER TABLE events.outbox DROP CONSTRAINT reject_confirmation")
	v = b.saveFile(t, "a.txt", data)
	if err := os.WriteFile(path(v.ID)+".bin", []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	b.request(t, "GET", filePath(v.ID), nil, 503)
	v = b.trash(t, v, true)
	b.request(t, "PUT", library+"/"+v.ID.String()+"/trash", api.Trash{CommandID: uuid.New(), ExpectedRevision: v.Revision}, 503)
	if len(b.usage(t, 0, 5).Items) != 0 {
		t.Fatal("inconsistent file was restored")
	}
}

func TestAssetsDisabled(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, func(c *config.Config) { c.DataDir = "" })
	b := s.signedIn(t, s.data.Author)
	p := response[api.Page](t, b, "GET", library, nil, 200)
	if p.Enabled || p.Items == nil || len(p.Items) > 0 {
		t.Fatal(p)
	}
	b.request(t, "POST", reserve, fileInput("file.txt", []byte("hi")), 503)
	b.request(t, "GET", "/api/threads/"+s.data.Shared.ID.String(), nil, 200)
}
