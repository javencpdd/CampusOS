package postgres_test

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	api "github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/postgres"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/paging"
	"github.com/campusos/CampusOS/tests/fixtures"
	"github.com/campusos/CampusOS/tools/performance"
)

type candidateTrace struct {
	sql  string
	args []any
}

func (c *candidateTrace) TraceQueryStart(ctx context.Context, _ *pgx.Conn, in pgx.TraceQueryStartData) context.Context {
	if strings.Contains(in.SQL, "FROM knowledge.search_items") {
		c.sql = in.SQL
		c.args = append([]any(nil), in.Args...)
	}
	return ctx
}

func (*candidateTrace) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func (c *candidateTrace) plan(t *testing.T, pool *pgxpool.Pool, name string) {
	t.Helper()
	var raw []byte
	if err := pool.QueryRow(t.Context(), "EXPLAIN (ANALYZE,BUFFERS,FORMAT JSON) "+c.sql, c.args...).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var plans []struct {
		Plan struct {
			Rows   int `json:"Actual Rows"`
			Writes int `json:"Temp Written Blocks"`
			Hits   int `json:"Shared Hit Blocks"`
			Reads  int `json:"Shared Read Blocks"`
		}
	}
	if err := json.Unmarshal(raw, &plans); err != nil || len(plans) != 1 {
		t.Fatal("invalid EXPLAIN", err)
	}
	p := plans[0].Plan
	if p.Writes > 0 || p.Rows > domain.BatchSize {
		t.Fatal("unexpected candidate plan", p)
	}
	var indexes []string
	for _, idx := range []string{"search_items_time", "search_items_terms", "search_items_scope", "Seq Scan"} {
		if strings.Contains(string(raw), idx) {
			indexes = append(indexes, idx)
		}
	}
	t.Logf("candidates=%s plans=%s rows=%d shared_hit=%d shared_read=%d temp_write=%d", name, strings.Join(indexes, ","), p.Rows, p.Hits, p.Reads, p.Writes)
}

// 90% campus-only, 10% public. Every hundredth public record has a
// less common term. The denied query has many candidates in another scope.
func TestKnowledgePlans(t *testing.T) {
	if os.Getenv("CAMPUSOS_PERFORMANCE") != "1" {
		t.Skip("run make modular-search-performance")
	}
	for _, n := range []int{10000, 100000} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			ctx := t.Context()
			cfg, pool := fixtures.Instance(t)
			visible, private := uuid.New(), uuid.New()
			if _, err := pool.Exec(ctx, `INSERT INTO knowledge.collections(id,name,audience,enabled)
     VALUES($1,'公开指南','public',true),($2,'校内指南','campus',true)`, visible, private); err != nil {
				t.Fatal(err)
			}
			terms := func(title string) []int64 { return domain.Terms(title, "教务处", "测试内容") }
			tag, err := pool.Exec(ctx, `WITH docs AS MATERIALIZED (
    SELECT gen_random_uuid() AS id,CASE WHEN i%10=0 THEN $2::uuid ELSE $3::uuid END AS scope,
     now()-i*interval '1 second' AS instant,
     CASE WHEN i%1000=0 THEN '开放时间延长' WHEN i%10=0 THEN '开放时间' ELSE '内部通知' END AS title,
     CASE WHEN i%1000=0 THEN $4::bigint[] WHEN i%10=0 THEN $5::bigint[] ELSE $6::bigint[] END AS terms
    FROM generate_series(1,$1) i
    ), items AS (
     INSERT INTO knowledge.materials(id,collection_id,published_revision,published_at)
     SELECT id,scope,1,instant FROM docs RETURNING id
    ), versions AS (
     INSERT INTO knowledge.material_versions(material_id,revision,action,title,origin,body,editor_id)
     SELECT id,1,'publish',title,'教务处','测试内容',$7 FROM docs
    ) INSERT INTO knowledge.search_items(kind,source_id,revision,scope_id,scope_revision,source_time,terms)
      SELECT 'material',id,1,scope,1,instant,terms FROM docs`,
				n, visible, private, terms("开放时间延长"), terms("开放时间"), terms("内部通知"), uuid.New())
			if err != nil || tag.RowsAffected() != int64(n) {
				t.Fatal("seed search", err)
			}
			for _, table := range []string{"knowledge.search_items", "knowledge.materials", "knowledge.material_versions"} {
				if _, err := pool.Exec(ctx, "VACUUM (ANALYZE) "+table); err != nil {
					t.Fatal(err)
				}
			}
			var bytes int64
			if err := pool.QueryRow(ctx, `SELECT pg_relation_size('knowledge.search_items_scope')`).Scan(&bytes); err != nil {
				t.Fatal(err)
			}
			t.Logf("scope_index_bytes=%d", bytes)
			pc := pool.Config()
			trace := &candidateTrace{}
			pc.ConnConfig.Tracer = trace
			observed, err := pgxpool.NewWithConfig(ctx, pc)
			if err != nil {
				t.Fatal(err)
			}
			defer observed.Close()
			store := postgres.New(db.New(observed))
			var cases []performance.SearchCase
			t.Logf("rows=%d public=%d", n, n/10)
			for _, tc := range []struct {
				name, query string
				want        int
			}{
				{"common", "开放时间", 20}, {"rare", "延长", min(20, n/1000)}, {"empty", "无匹配", 0}, {"inaccessible", "内部通知", 0},
			} {
				rows, err := store.Candidates(ctx, domain.Terms(tc.query), []uuid.UUID{visible}, nil, paging.Position{})
				if err != nil || min(20, len(rows)) != tc.want {
					t.Fatal(tc.name, len(rows), err)
				}
				trace.plan(t, pool, tc.name)
				cases = append(cases, performance.SearchCase{Name: tc.name, Input: api.Search{Query: tc.query, Area: "material"}, Rows: tc.want})
			}
			performance.RunSearch(t, cfg, cases)
		})
	}
}
