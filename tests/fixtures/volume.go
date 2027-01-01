package fixtures

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/internal/platform/db"
)

// Volume adds deterministic distributions to the two fixture threads, for
// planner and HTTP experiments on separate disposable databases.
type Volume struct {
	Campus
	Rare     uuid.UUID
	DeepTime time.Time
	DeepID   uuid.UUID
}

func Populate(t testing.TB, pool *pgxpool.Pool, total int) Volume {
	t.Helper()
	ctx := t.Context()
	campus, err := Seed(ctx, db.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	v := Volume{Campus: campus}
	ids := []uuid.UUID{v.Board.ID}
	for i := 1; i < 9; i++ {
		var id uuid.UUID
		if err = pool.QueryRow(ctx, "INSERT INTO community.boards(name) VALUES ('版块'||$1::integer) RETURNING id", i).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	v.Rare = ids[8]
	begin := time.Now()
	result, err := pool.Exec(ctx, `INSERT INTO community.threads(board_id,author_id,title,body,visibility,status,created_at,kind,feed_label,archived)
 SELECT ($1::uuid[])[CASE WHEN g%101=0 THEN 9 ELSE 1+g%8 END],CASE WHEN g%3=0 THEN $2::uuid ELSE $3::uuid END,
 '讨论'||g,repeat('校园交流',50),CASE WHEN g%7=0 THEN 'owner' ELSE 'members' END,
 CASE WHEN g%11=0 THEN 'withdrawn' ELSE 'published' END,
 '2023-01-01 00:00:00+00'::timestamptz + (g/10)*interval '1 second',
 CASE WHEN g%7<>0 AND g%17=0 THEN 'secondhand' ELSE 'post' END,
 CASE WHEN g%7<>0 AND g%17=0 THEN CASE WHEN g%5=0 THEN '已成交' ELSE '在售' END ELSE '' END,
 (g%7<>0 AND g%17=0 AND g%5=0)
 FROM generate_series(1,$4::integer) AS g`, ids, v.Reader.Account.ID, v.Author.Account.ID, total-2)
	if err != nil || result.RowsAffected() != int64(total-2) {
		t.Fatalf("bulk insert: %v", err)
	}
	bulk := time.Since(begin)
	if _, err = pool.Exec(ctx, "ANALYZE community.threads; ANALYZE community.boards"); err != nil {
		t.Fatal(err)
	}
	var indexes, feed, filtered, kind, mineKind int64
	err = pool.QueryRow(ctx, `SELECT pg_indexes_size('community.threads'),pg_relation_size('community.threads_member_feed'),
 pg_relation_size('community.threads_mine_board'),pg_relation_size('community.threads_feed_kind'),
 pg_relation_size('community.threads_mine_kind')`).Scan(&indexes, &feed, &filtered, &kind, &mineKind)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("rows=%d insert_ms=%d index_bytes=%d feed_bytes=%d mine_board_bytes=%d kind_bytes=%d mine_kind_bytes=%d", total, bulk.Milliseconds(), indexes, feed, filtered, kind, mineKind)
	// Pick a position with exactly 40 older visible rows. No OFFSET is used
	// by a measured request.
	err = pool.QueryRow(ctx, `SELECT created_at,id FROM community.threads WHERE status='published' AND visibility='members' AND NOT archived
 ORDER BY created_at,id OFFSET 40 LIMIT 1`).Scan(&v.DeepTime, &v.DeepID)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
