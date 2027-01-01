package postgres_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/tests/fixtures"
)

// This is called only in TestListPlan on its freshly created child database,
// after the workload has stopped. Both DDL and inserts are rolled back.
func compareWriteCost(t *testing.T, pool *pgxpool.Pool, v fixtures.Volume) {
	measureWriteCost(t, pool, v, "post", "all", "DROP INDEX community.threads_member_feed,community.threads_mine_board,community.threads_feed_kind,community.threads_mine_kind")
	for _, kind := range []string{"post", "secondhand"} {
		measureWriteCost(t, pool, v, kind, "mine_kind", "DROP INDEX community.threads_mine_kind")
	}
}
func measureWriteCost(t *testing.T, pool *pgxpool.Pool, v fixtures.Volume, kind, group, drop string) {
	ctx := t.Context()
	var elapsed, wal [2][]float64
	for i := range 10 {
		option := (i + i/2) % 2
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if option == 0 {
			_, err = tx.Exec(ctx, drop)
			if err != nil {
				_ = tx.Rollback(ctx)
				t.Fatal(err)
			}
		}
		var data []byte
		err = tx.QueryRow(ctx, `EXPLAIN (ANALYZE, BUFFERS, WAL, FORMAT JSON)
 INSERT INTO community.threads(board_id,author_id,title,body,visibility,kind)
 SELECT $1,$2,'测量'||g,repeat('校园交流',50),'members',$3 FROM generate_series(1,500) g`, v.Board.ID, v.Reader.Account.ID, kind).Scan(&data)
		if rollback := tx.Rollback(ctx); rollback != nil {
			t.Fatal(rollback)
		}
		if err != nil {
			t.Fatal(err)
		}
		var result []struct {
			Exec float64 `json:"Execution Time"`
			Plan struct {
				WAL float64 `json:"WAL Bytes"`
			}
		}
		if json.Unmarshal(data, &result) != nil || len(result) != 1 || result[0].Plan.WAL <= 0 {
			t.Fatal("missing WAL measurement")
		}
		elapsed[option] = append(elapsed[option], result[0].Exec)
		wal[option] = append(wal[option], result[0].Plan.WAL)
	}
	for i := range 2 {
		slices.Sort(elapsed[i])
		slices.Sort(wal[i])
		t.Logf("kind=%s indexes=%s enabled=%t batch=500 runs=5 median_ms=%.3f median_wal_bytes=%.0f", kind, group, i == 1, elapsed[i][2], wal[i][2])
	}
}
