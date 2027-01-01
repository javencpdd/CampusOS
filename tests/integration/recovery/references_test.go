package recovery_test

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/app/maintenance"
	"github.com/campusos/CampusOS/internal/operations/backup"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestReferencesInspectBothDirectionsAndRefuseBackup(t *testing.T) {
	t.Parallel()
	cfg, pool := fixtures.Instance(t)
	ctx := t.Context()
	d := db.New(pool)
	site, err := fixtures.Seed(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	owner := site.Author.Account.ID
	obj := original(t, pool, cfg.DataDir, owner, picture.Bytes())
	run := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	run(`UPDATE assets.objects SET media_type='image/png',name='原件.png',state='trash',deadline=now()+interval '1 day';
 UPDATE documents.versions SET media_type='image/png',name='原件.png'`)
	// Simulate many independent documents retaining one trashed original.
	run(`WITH heads AS (
 INSERT INTO documents.items(id,owner_id,title,trashed)
 SELECT gen_random_uuid(),$1,'保留版本',i%2=0 FROM generate_series(1,256) n(i) RETURNING id
 ), versions AS (
 INSERT INTO documents.versions(document_id,number,binding_id,object_id,name,media_type,size_bytes)
 SELECT id,1,gen_random_uuid(),$2,'原件.png','image/png',$3 FROM heads RETURNING binding_id,object_id
 )
 INSERT INTO assets.bindings(id,object_id,source) SELECT binding_id,object_id,'documents' FROM versions`, owner, obj, picture.Len())
	run(`WITH profile AS (
 INSERT INTO space.profiles(owner_id,binding_id,object_id) VALUES ($1,gen_random_uuid(),$2) RETURNING binding_id,object_id
 ) INSERT INTO assets.bindings(id,object_id,source) SELECT binding_id,object_id,'space' FROM profile`, owner, obj)
	run(`UPDATE community.threads SET kind='article',status='withdrawn',author_id=$1 WHERE id=$2`, owner, site.Shared.ID)
	run(`WITH a AS (
 INSERT INTO publishing.articles(thread_id,current_revision) VALUES($1,1) RETURNING thread_id
 ), f AS (
 INSERT INTO publishing.attachments(id,thread_id,object_id,position,name,media_type,size_bytes,caption,inline_image)
 SELECT gen_random_uuid(),thread_id,$2,0,'原件.png','image/png',$3,'',false FROM a RETURNING id,object_id
 ) INSERT INTO assets.bindings(id,object_id,source) SELECT id,object_id,'publishing' FROM f`, site.Shared.ID, obj, picture.Len())
	check := func(want int64) {
		t.Helper()
		report, err := maintenance.Inspect(ctx, d, cfg.DataDir, true)
		if err != nil || report.BrokenBindings != want || report.Examined != 1 || report.Clean() != (want == 0) {
			t.Fatalf("want %d mismatches, got %+v %v", want, report, err)
		}
	}
	check(0)
	run("UPDATE publishing.attachments SET name='错误.png'")
	check(1)
	run("UPDATE publishing.attachments SET name='原件.png'; UPDATE community.threads SET kind='post' WHERE kind='article'")
	check(1)
	run("UPDATE community.threads SET kind='article' WHERE id=$1", site.Shared.ID)
	run("UPDATE space.profiles SET owner_id=$1", site.Reader.Account.ID)
	check(1)
	run("UPDATE space.profiles SET owner_id=$1", owner)
	run("UPDATE documents.versions SET object_id=$1 WHERE binding_id=(SELECT binding_id FROM documents.versions ORDER BY binding_id DESC LIMIT 1)", uuid.New())
	check(1)
	run("UPDATE documents.versions SET object_id=$1", obj)
	check(0)
	// Equal counts still cannot hide a missing claim and an unrelated hold.
	run("UPDATE assets.bindings SET id=gen_random_uuid() WHERE source='space'")
	check(2)
	pool.Close()
	dest := filepath.Join(t.TempDir(), "rejected")
	if _, err := backup.Create(ctx, cfg, dest, maintenance.InspectSnapshot); !errors.Is(err, backup.ErrObjects) {
		t.Fatal(err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("partial snapshot visible")
	}
}
