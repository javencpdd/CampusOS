package http_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/domains/assets"
	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/identity"
	identityapi "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
)

const library = "/api/assets"
const reserve = library + "/reservations"

func filePath(id uuid.UUID) string { return library + "/" + id.String() + "/bytes" }
func fileInput(name string, data []byte) api.Reserve {
	return api.Reserve{CommandID: uuid.New(), Name: name, Size: int64(len(data)), SHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
}

func (b browser) upload(t *testing.T, id uuid.UUID, data []byte, want int) api.Version {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), "PUT", b.root+filePath(id), bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	r, err := b.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	payload, err := io.ReadAll(r.Body)
	if err != nil || r.Header.Get("Cache-Control") != "no-store" || r.Header.Get("X-Request-ID") == "" || r.StatusCode != want {
		t.Fatalf("upload status=%d want=%d body=%q err=%v", r.StatusCode, want, payload, err)
	}
	var v api.Version
	if want == 200 {
		if json.Unmarshal(payload, &v) != nil || v.ID != id || v.Revision != 2 {
			t.Fatal("bad confirmation", string(payload))
		}
	}
	return v
}

func (b browser) saveFile(t *testing.T, name string, data []byte) api.Version {
	t.Helper()
	v := response[api.Version](t, b, "POST", reserve, fileInput(name, data), 201)
	return b.upload(t, v.ID, data, 200)
}
func (b browser) usage(t *testing.T, reserved, used int64) api.Page {
	t.Helper()
	page := response[api.Page](t, b, "GET", library, nil, 200)
	if !page.Enabled || page.Items == nil || page.Usage.Reserved != reserved || page.Usage.Used != used {
		t.Fatalf("usage=%+v want %d %d", page, reserved, used)
	}
	return page
}
func (b browser) trash(t *testing.T, v api.Version, yes bool) api.Version {
	t.Helper()
	return response[api.Version](t, b, "PUT", library+"/"+v.ID.String()+"/trash",
		api.Trash{CommandID: uuid.New(), ExpectedRevision: v.Revision, Trashed: yes}, 200)
}

func TestAssetsUploadQuotaAndTrash(t *testing.T) {
	t.Parallel()
	raw := []byte("你好，校园")
	size := int64(len(raw))
	s := startConfigured(t, func(c *config.Config) { pause(c); c.AssetQuota = size })
	b := s.signedIn(t, s.data.Author)
	other := s.signedIn(t, s.data.Reader)
	in := fileInput("交流.txt", raw)
	first := response[api.Version](t, b, "POST", reserve, in, 201)
	if first.Revision != 1 || first != response[api.Version](t, b, "POST", reserve, in, 201) {
		t.Fatal(first)
	}
	if p := b.usage(t, size, 0); len(p.Items) != 0 || p.Usage.Capacity != size {
		t.Fatal(p)
	}
	b.request(t, "GET", filePath(first.ID), nil, 404)
	other.upload(t, first.ID, raw, 404)
	other.request(t, "DELETE", library+"/"+first.ID.String()+"/reservation", nil, 404)
	second := b.upload(t, first.ID, raw, 200)
	b.upload(t, first.ID, raw, 200)
	b.upload(t, first.ID, bytes.Repeat([]byte("a"), len(raw)), 409)
	data, res := b.request(t, "GET", filePath(first.ID), nil, 200)
	typ, params, err := mime.ParseMediaType(res.Header.Get("Content-Disposition"))
	if err != nil || typ != "attachment" || params["filename"] != in.Name || res.Header.Get("Content-Type") != "application/octet-stream" || !bytes.Equal(raw, data) {
		t.Fatal("download did not match")
	}
	other.request(t, "GET", filePath(first.ID), nil, 404)
	other.request(t, "PUT", library+"/"+first.ID.String()+"/trash", api.Trash{CommandID: uuid.New(), ExpectedRevision: 2, Trashed: true}, 404)
	other.usage(t, 0, 0)
	p := b.usage(t, 0, size)
	if len(p.Items) != 1 || p.Items[0].Name != in.Name || p.Items[0].Version != second {
		t.Fatal(p)
	}
	v := b.trash(t, second, true)
	if v.Revision != 3 || len(b.usage(t, 0, size).Items) != 0 {
		t.Fatal(v)
	}
	b.request(t, "GET", filePath(first.ID), nil, 404)
	b.request(t, "PUT", library+"/"+first.ID.String()+"/trash", api.Trash{CommandID: uuid.New(), ExpectedRevision: 2}, 409)
	bin := response[api.Page](t, b, "GET", library+"?view=trash", nil, 200)
	if len(bin.Items) != 1 || bin.Items[0].ID != v.ID {
		t.Fatal(bin)
	}
	in.CommandID = uuid.New()
	payload, _ := b.request(t, "POST", reserve, in, 409)
	if !bytes.Contains(payload, []byte("quota_exhausted")) {
		t.Fatal(string(payload))
	}
	if v = b.trash(t, v, false); v.Revision != 4 {
		t.Fatal(v)
	}
	b.request(t, "GET", filePath(v.ID), nil, 200)
	b.request(t, "DELETE", library+"/"+v.ID.String()+"/reservation", nil, 409)
}

func TestAssetsReservationRaceAndExpiredWriter(t *testing.T) {
	t.Parallel()
	var dir string
	s := startConfigured(t, func(c *config.Config) { pause(c); dir = c.DataDir; c.AssetQuota = 6 })
	b := s.signedIn(t, s.data.Author)
	in := fileInput("说明.txt", []byte("hello"))
	other := in
	other.CommandID = uuid.New()
	if got := simultaneous(t, b, "POST", reserve, in, other); !slices.Equal(got, []int{201, 409}) {
		t.Fatal(got)
	}
	b.usage(t, 5, 0)
	var id uuid.UUID
	if err := s.pool.QueryRow(t.Context(), "SELECT id FROM assets.objects WHERE state='reserved'").Scan(&id); err != nil {
		t.Fatal(err)
	}
	path := library + "/" + id.String() + "/reservation"
	for range 2 {
		b.request(t, "DELETE", path, nil, 204)
	}
	b.usage(t, 0, 0)
	pending := response[api.Version](t, b, "POST", reserve, fileInput("另存.txt", []byte("hello")), 201)
	s.exec(t, "UPDATE assets.objects SET state='writing', deadline=now()-interval '1 second' WHERE id=$1", pending.ID)
	shard := filepath.Join(dir, "objects", pending.ID.String()[:2])
	if err := os.MkdirAll(shard, 0700); err != nil {
		t.Fatal(err)
	}
	part := filepath.Join(shard, pending.ID.String()+".part")
	if err := os.WriteFile(part, []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	d := db.New(s.pool)
	m := openLibrary(t, d, dir)
	sweep(t, m)
	if _, err := os.Stat(part); !os.IsNotExist(err) {
		t.Fatal("expired stage retained")
	}
	b.usage(t, 0, 0)
	b.upload(t, pending.ID, []byte("hello"), 409)
}

func openLibrary(t *testing.T, d *db.Database, dir string) *assets.Module {
	t.Helper()
	v, err := assets.Connect(t.Context(), d, dir)
	if err != nil {
		t.Fatal(err)
	}
	return assets.New(d, identity.New(d), v, 0)
}
func sweep(t *testing.T, m *assets.Module) {
	t.Helper()
	for range 8 {
		more, err := m.Sweep(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if !more {
			return
		}
	}
	t.Fatal("unexpected work remains")
}

func TestAssetsBindingRetentionAndRecovery(t *testing.T) {
	t.Parallel()
	var cfg config.Config
	s := startConfigured(t, func(c *config.Config) { pause(c); cfg = *c })
	b := s.signedIn(t, s.data.Author)
	data := []byte("lecture notes")
	v := b.saveFile(t, "讲座.txt", data)
	d := db.New(s.pool)
	m := openLibrary(t, d, cfg.DataDir)
	who, err := identity.New(d).SignIn(t.Context(), identityapi.User, s.data.Author.Login, s.data.Author.Password)
	if err != nil {
		t.Fatal(err)
	}
	bind := api.Binding{ID: uuid.New(), ObjectID: v.ID, Source: "publishing"}
	if _, err = m.Bind(t.Context(), who.Account.Actor, bind, 2); err == nil {
		t.Fatal("bound outside of source command")
	}
	err = d.Within(t.Context(), func(ctx context.Context) error {
		_, err := m.Bind(ctx, who.Account.Actor, bind, v.Revision)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	v = b.trash(t, v, true)
	s.exec(t, "UPDATE assets.objects SET deadline=now() WHERE id=$1", v.ID)
	sweep(t, m)
	f, err := m.OpenBound(t.Context(), bind)
	if err != nil {
		t.Fatal(err)
	}
	f.File.Close()
	b.request(t, "GET", filePath(v.ID), nil, 404)
	wrong := bind
	wrong.Source = "documents"
	if _, err = m.OpenBound(t.Context(), wrong); err == nil {
		t.Fatal("cross-owner binding")
	}
	if err = d.Within(t.Context(), func(ctx context.Context) error { return m.Unbind(ctx, bind) }); err != nil {
		t.Fatal(err)
	}
	if _, err = m.OpenBound(t.Context(), bind); err == nil {
		t.Fatal("removed binding readable")
	}
	s.exec(t, "UPDATE assets.objects SET deadline=now() WHERE id=$1", v.ID)
	s.exec(t, "ALTER TABLE events.outbox ADD CONSTRAINT stop_purge CHECK(name<>'assets.object.purged')")
	if _, err = m.Sweep(t.Context()); err == nil {
		t.Fatal("fault not exercised")
	}
	b.usage(t, 0, int64(len(data)))
	b.request(t, "PUT", library+"/"+v.ID.String()+"/trash", api.Trash{CommandID: uuid.New(), ExpectedRevision: v.Revision}, 409)
	s.exec(t, "ALTER TABLE events.outbox DROP CONSTRAINT stop_purge")
	s.exec(t, "UPDATE assets.objects SET deadline=now() WHERE id=$1", v.ID)
	sweep(t, m)
	sweep(t, m)
	b.usage(t, 0, 0)
	dir := cfg.DataDir
	for _, missing := range []string{"", t.TempDir()} {
		cfg.DataDir = missing
		if server, err := app.Start(t.Context(), cfg); err == nil {
			server.Stop()
			t.Fatal("missing volume allowed")
		}
	}
	if err = os.WriteFile(filepath.Join(dir, "objects", ".volume-id"), []byte(uuid.NewString()+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	b.request(t, "GET", library, nil, 503)
}
