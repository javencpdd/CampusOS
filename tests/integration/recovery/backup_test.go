package recovery_test

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/internal/app/maintenance"
	"github.com/campusos/CampusOS/internal/domains/assets"
	"github.com/campusos/CampusOS/internal/operations/backup"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

// Use a real volume with a held document and a deferred current-version
// reference. Payload generation is independent of the HTTP upload path.
func original(t *testing.T, pool *pgxpool.Pool, root string, owner uuid.UUID, data []byte) uuid.UUID {
	t.Helper()
	ctx := t.Context()
	if _, err := assets.Connect(ctx, db.New(pool), root); err != nil {
		t.Fatal(err)
	}
	id, doc, binding := uuid.New(), uuid.New(), uuid.New()
	key := id.String()
	shard := filepath.Join(root, "objects", key[:2])
	if err := os.MkdirAll(shard, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shard, key+".bin"), data, 0600); err != nil {
		t.Fatal(err)
	}
	_, err := pool.Exec(ctx, `WITH q AS (
 INSERT INTO assets.quotas(owner_id,capacity,used) VALUES($2,67108864,$3) RETURNING owner_id
 ), o AS (
 INSERT INTO assets.objects(id,owner_id,name,media_type,size_bytes,sha256,state)
 SELECT $1,owner_id,'资料.txt','text/plain',$3,$4,'ready' FROM q RETURNING id
 ), b AS (
 INSERT INTO assets.bindings(id,object_id,source) SELECT $5,id,'documents' FROM o
 ), d AS (
 INSERT INTO documents.items(id,owner_id,title) VALUES($6,$2,'课堂笔记') RETURNING id
 ) INSERT INTO documents.versions(document_id,number,binding_id,object_id,name,media_type,size_bytes)
 SELECT id,1,$5,$1,'资料.txt','text/plain',$3 FROM d`, id, owner, len(data), fmt.Sprintf("%x", sha256.Sum256(data)), binding, doc)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestSnapshotExportVerifyAndRejectChanges(t *testing.T) {
	ctx := t.Context()
	cfg, pool := fixtures.Instance(t)
	cfg.MailRelay = `{"url":"https://example.invalid/PRIVATE_URL","credential":"RELAY","key":"MAIL"}`
	cfg.ModelCatalog = `{"version":1,"providers":[{"credential":"MODEL"}],"models":[]}`
	t.Setenv("CAMPUSOS_MODEL_TOKEN_MODEL", "PRIVATE_TOKEN")
	root := t.TempDir()
	path := filepath.Join(root, "export")
	if _, err := backup.Create(ctx, cfg, path, maintenance.InspectSnapshot); !errors.Is(err, db.ErrBusy) {
		t.Fatal("admitted online backup", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("unfinished backup visible")
	}
	data := bytes.Repeat([]byte("12345678"), 1<<20)
	site, _ := fixtures.Interrupted(t, pool)
	id := original(t, pool, cfg.DataDir, site.Reader.Account.ID, data).String()
	pool.Close()
	saved, err := backup.Create(ctx, cfg, path, maintenance.InspectSnapshot)
	if err != nil {
		t.Fatal("export", err)
	}
	if saved.Manifest.Files.Count != 1 || saved.Manifest.Files.Bytes != int64(len(data)) || len(saved.Manifest.Tables) < 50 {
		t.Fatal("snapshot inventory incomplete")
	}
	if got := strings.Join(saved.Manifest.Keys, ","); got != "CAMPUSOS_MAIL_SEAL_MAIL,CAMPUSOS_MAIL_TOKEN_RELAY,CAMPUSOS_MODEL_TOKEN_MODEL" {
		t.Fatal("bad references", got)
	}
	raw, err := os.ReadFile(filepath.Join(path, "manifest.json"))
	if err != nil || bytes.Contains(raw, []byte("PRIVATE_")) || bytes.Contains(raw, []byte(site.Reader.Login)) || bytes.Contains(raw, []byte("资料.txt")) {
		t.Fatal("manifest exposed unnecessary data", err)
	}
	if _, err = backup.Create(ctx, cfg, path, maintenance.InspectSnapshot); !errors.Is(err, backup.ErrExists) {
		t.Fatal("overwrite", err)
	}
	if _, err = backup.Verify(ctx, path, saved.Digest); err != nil {
		t.Fatal(err)
	}
	if _, err = backup.Verify(ctx, path, strings.Repeat("0", 64)); !errors.Is(err, backup.ErrInvalid) {
		t.Fatal("wrong digest", err)
	}
	file := filepath.Join(path, "objects", id[:2], id+".bin")
	info, err := os.Stat(file)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("private mode", err)
	}
	failed := func() {
		t.Helper()
		if _, err = backup.Verify(ctx, path, saved.Digest); err == nil {
			t.Fatal("accepted inconsistent snapshot")
		}
	}
	if err = os.Remove(file); err != nil {
		t.Fatal(err)
	}
	failed()
	if err = os.Symlink(filepath.Join(cfg.DataDir, "objects", id[:2], id+".bin"), file); err != nil {
		t.Fatal(err)
	}
	failed()
	if err = os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = backup.Verify(ctx, path, saved.Digest); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(path, "database", "identity.sessions.copy"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	failed()
}

func TestSnapshotRequiresCleanInputs(t *testing.T) {
	ctx := t.Context()
	cfg, pool := fixtures.Instance(t)
	if _, err := assets.Connect(ctx, db.New(pool), cfg.DataDir); err != nil {
		t.Fatal(err)
	}
	pool.Close()
	path := filepath.Join(t.TempDir(), "backup")
	if err := os.WriteFile(filepath.Join(cfg.DataDir, "objects", "orphan"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := backup.Create(ctx, cfg, path, maintenance.InspectSnapshot); !errors.Is(err, backup.ErrObjects) {
		t.Fatal("untracked", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("partial snapshot remained")
	}
	for _, bad := range []string{"relative", filepath.Join(cfg.DataDir, "archive"), filepath.Dir(cfg.DataDir), cfg.DataDir} {
		if _, err := backup.Create(ctx, cfg, bad, maintenance.InspectSnapshot); !errors.Is(err, backup.ErrPath) {
			t.Fatal("overlap accepted", err)
		}
	}
	cfg.DataDir = ""
	report, err := backup.Create(ctx, cfg, path, maintenance.InspectSnapshot)
	if err != nil || report.Manifest.Files.Volume != uuid.Nil {
		t.Fatal("text-only export", err)
	}
}
