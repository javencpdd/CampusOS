package http_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/app/maintenance"
	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
)

func TestAssetsInspectionDetectsDriftAndRestrictsSummary(t *testing.T) {
	t.Parallel()
	var root string
	s := startConfigured(t, func(c *config.Config) { root = c.DataDir; pause(c) })
	author := s.signedIn(t, s.data.Author)
	admin := s.owner(t)
	restricted := s.withReviewer(t, admin)
	d := db.New(s.pool)
	const summary = "/api/admin/assets"
	author.request(t, "GET", summary, nil, 401)
	restricted.request(t, "GET", summary, nil, 403)
	first := author.saveFile(t, "私人笔记.txt", []byte("personal"))
	second := author.saveFile(t, "活动.txt", []byte("office"))
	if check, err := maintenance.Inspect(t.Context(), d, root, false); err != nil || !check.Clean() || check.Examined != 2 {
		t.Fatal(check, err)
	}
	initial := response[api.Overview](t, admin, "GET", summary, nil, 200)
	if !initial.Enabled || !initial.Available || initial.Ready != 2 || initial.Used != 14 || initial.Owners != 1 || len(initial.Recent) != 0 {
		t.Fatal(initial)
	}
	path := func(id uuid.UUID) string { return filepath.Join(root, "objects", id.String()[:2], id.String()+".bin") }
	if err := os.Remove(path(first.ID)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path(second.ID), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	unknown := filepath.Join(root, "objects", "unregistered")
	if err := os.WriteFile(unknown, []byte("never-delete"), 0600); err != nil {
		t.Fatal(err)
	}
	s.exec(t, "UPDATE assets.quotas SET used=0")
	reservation := response[api.Version](t, author, "POST", reserve, fileInput("未完成.txt", []byte("hello")), 201)
	s.exec(t, "INSERT INTO assets.bindings(id,object_id,source) VALUES(gen_random_uuid(),$1,'test')", reservation.ID)
	fault, err := maintenance.Inspect(t.Context(), d, root, true)
	if err != nil || fault.Clean() || fault.CheckedAt.IsZero() || fault.Examined != 2 || fault.Untracked != 1 || fault.Missing != 1 || fault.Corrupt != 1 || fault.QuotaDrift != 1 || fault.Pending != 1 || fault.BrokenBindings != 1 {
		t.Fatal(fault, err)
	}
	got := response[api.Overview](t, admin, "GET", summary, nil, 200)
	if got.Bindings != 1 || len(got.Recent) != 1 || got.Recent[0].Corrupt != 1 || got.Recent[0].Missing != 1 {
		t.Fatal(got)
	}
	payload, _ := admin.request(t, "GET", summary, nil, 200)
	for _, private := range []string{"私人笔记", "personal", root, first.ID.String(), s.data.Author.Account.ID.String(), "unregistered"} {
		if bytes.Contains(payload, []byte(private)) {
			t.Fatal("metadata in overview")
		}
	}
	if content, err := os.ReadFile(unknown); err != nil || string(content) != "never-delete" {
		t.Fatal("inspection modified unknown file")
	}
	s.exec(t, "ALTER TABLE audit.entries ADD CONSTRAINT block_inspections CHECK(action<>'assets.inspect') NOT VALID")
	if _, err = maintenance.Inspect(t.Context(), d, root, true); err == nil {
		t.Fatal("did not exercise inspection audit failure")
	}
	if page := response[api.Overview](t, admin, "GET", summary, nil, 200); len(page.Recent) != 1 {
		t.Fatal("inspection persisted after audit failure")
	}
}
