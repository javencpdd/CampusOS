package http_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

func fetchPage(t *testing.T, b browser, query string) api.ThreadPage {
	t.Helper()
	raw, _ := b.request(t, "GET", "/api/threads"+query, nil, 200)
	var page api.ThreadPage
	if err := json.Unmarshal(raw, &page); err != nil || page.Items == nil || bytes.Contains(raw, []byte(`"body":`)) || bytes.Contains(raw, []byte(`"authorId":`)) {
		t.Fatalf("unsafe list: %s", raw)
	}
	return page
}

func TestMemberAndMineListsRespectVisibility(t *testing.T) {
	t.Parallel()
	s := start(t)
	guest := newBrowser(t, s.root)
	guest.request(t, "GET", "/api/boards", nil, 401)
	guest.request(t, "GET", "/api/threads", nil, 401)
	author, reader := s.signedIn(t, s.data.Author), s.signedIn(t, s.data.Reader)
	s.exec(t, "INSERT INTO community.boards(name,enabled) VALUES ('停用版块',false)")
	boards, _ := author.request(t, "GET", "/api/boards", nil, 200)
	var enabled api.BoardList
	if json.Unmarshal(boards, &enabled) != nil || len(enabled.Items) != 1 || enabled.Items[0] != s.data.Board {
		t.Fatal("board scope")
	}
	for _, b := range []browser{author, reader} {
		page := fetchPage(t, b, "")
		if len(page.Items) != 1 || page.Items[0].ID != s.data.Shared.ID || page.Items[0].Visibility != api.Members {
			t.Fatal("private data in common feed")
		}
	}
	mine := fetchPage(t, author, "?scope=mine&boardId="+s.data.Board.ID.String())
	if len(mine.Items) != 2 || !mine.Items[0].Mine || !mine.Items[1].Mine {
		t.Fatal("missing private thread")
	}
	if len(fetchPage(t, reader, "?scope=mine").Items) != 0 {
		t.Fatal("foreign private post")
	}
	for _, query := range []string{"?boardId=" + uuid.NewString(), "?scope=members&boardId=" + uuid.NewString()} {
		if len(fetchPage(t, reader, query).Items) != 0 {
			t.Fatal("wrong board")
		}
	}
	for _, query := range []string{"?owner=" + s.data.Author.Account.ID.String(), "?scope=admin", "?cursor=x", "?scope=mine&scope=members", "?boardId=bad"} {
		reader.request(t, "GET", "/api/threads"+query, nil, 400)
	}
	s.exec(t, "UPDATE community.threads SET status='withdrawn' WHERE id=$1", s.data.Shared.ID)
	if len(fetchPage(t, reader, "").Items) > 0 || len(fetchPage(t, author, "?scope=mine").Items) != 1 {
		t.Fatal("withdrawal stale")
	}
	s.exec(t, "UPDATE community.boards SET enabled=false")
	if len(fetchPage(t, author, "?scope=mine").Items) > 0 {
		t.Fatal("disabled board stale")
	}
	raw, _ := reader.request(t, "GET", "/api/boards", nil, 200)
	if !bytes.Contains(raw, []byte(`"items":[]`)) {
		t.Fatal("empty board list must be an array")
	}
}

func TestKeysetPaginationAgainstTiesAndInserts(t *testing.T) {
	t.Parallel()
	s := start(t)
	b := s.signedIn(t, s.data.Author)
	s.exec(t, `INSERT INTO community.threads(board_id,author_id,title,body,visibility,created_at)
 SELECT $1,$2,'第'||g||'篇',repeat('文',220),'members','2022-01-01'::timestamptz FROM generate_series(1,40)g`, s.data.Board.ID, s.data.Author.Account.ID)
	first := fetchPage(t, b, "")
	if len(first.Items) != 20 || first.NextCursor == "" {
		t.Fatal("missing first continuation")
	}
	b.request(t, "GET", "/api/threads?scope=mine&cursor="+first.NextCursor, nil, 400)
	b.request(t, "GET", "/api/threads?boardId="+s.data.Board.ID.String()+"&cursor="+first.NextCursor, nil, 400)
	b.request(t, "POST", "/api/threads", s.thread(), 201)
	second := fetchPage(t, b, "?cursor="+first.NextCursor)
	if len(second.Items) != 20 || second.NextCursor == "" {
		t.Fatal("missing second continuation")
	}
	last := fetchPage(t, b, "?cursor="+second.NextCursor)
	if len(last.Items) != 1 || last.NextCursor != "" {
		t.Fatal("unexpected final page")
	}
	seen := map[uuid.UUID]bool{}
	var prev api.ThreadSummary
	for _, page := range []api.ThreadPage{first, second, last} {
		for _, row := range page.Items {
			if seen[row.ID] || row.ID == uuid.Nil || row.Board != s.data.Board {
				t.Fatal("duplicate or wrong key")
			}
			if row.ID != s.data.Shared.ID && row.Excerpt != strings.Repeat("文", 140) {
				t.Fatal("wrong excerpt")
			}
			if !prev.CreatedAt.IsZero() && (prev.CreatedAt.Before(row.CreatedAt) || prev.CreatedAt.Equal(row.CreatedAt) && prev.ID.String() <= row.ID.String()) {
				t.Fatal("ordering changed")
			}
			prev = row
			seen[row.ID] = true
		}
	}
	if len(seen) != 41 {
		t.Fatalf("retrieved %d distinct posts", len(seen))
	}
	s.exec(t, "UPDATE community.threads SET status='withdrawn' WHERE created_at < '2023-01-01'")
	if len(fetchPage(t, b, "?cursor="+first.NextCursor).Items) != 0 {
		t.Fatal("stale cursor bypasses withdrawal")
	}
}
