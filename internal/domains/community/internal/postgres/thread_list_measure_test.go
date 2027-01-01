package postgres_test

import (
	"encoding/json"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
	"github.com/campusos/CampusOS/internal/domains/community/internal/postgres"
	"github.com/campusos/CampusOS/tests/fixtures"
	"github.com/campusos/CampusOS/tools/performance"
)

type plan struct {
	Type     string `json:"Node Type"`
	Index    string `json:"Index Name"`
	Writes   int    `json:"Temp Written Blocks"`
	Hits     int    `json:"Shared Hit Blocks"`
	Rows     int    `json:"Actual Rows"`
	Children []plan `json:"Plans"`
}

func (p plan) describe() string {
	name := p.Type
	if p.Index != "" {
		name += "[" + p.Index + "]"
	}
	var children []string
	for _, c := range p.Children {
		children = append(children, c.describe())
	}
	if len(children) > 0 {
		name += "(" + strings.Join(children, ",") + ")"
	}
	return name
}

func TestListPlan(t *testing.T) {
	if os.Getenv("CAMPUSOS_PERFORMANCE") != "1" {
		t.Skip("run make modular-list-performance")
	}
	for _, n := range []int{10000, 100000} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			cfg, pool := fixtures.Instance(t)
			cases := []performance.PageCase{}
			v := fixtures.Populate(t, pool, n)
			for _, c := range []struct {
				name   string
				filter domain.Selection
				rows   int
			}{
				{"first", domain.Selection{}, 21},
				{"kind", domain.Selection{Kind: api.Secondhand}, 21},
				{"kind_board", domain.Selection{Kind: api.Secondhand, BoardID: v.Board.ID}, 21},
				{"kind_mine", domain.Selection{Kind: api.Secondhand, Mine: true}, 21},
				{"kind_empty", domain.Selection{Kind: api.MutualAid}, 0},
				{"kind_mine_empty", domain.Selection{Mine: true, Kind: api.MutualAid}, 0},
				{"deep", domain.Selection{Before: v.DeepTime, BeforeID: v.DeepID}, 21},
				{"empty", domain.Selection{Before: time.Unix(0, 0), BeforeID: v.DeepID}, 0},
				{"board", domain.Selection{BoardID: v.Board.ID}, 21},
				{"mine", domain.Selection{Mine: true}, 21},
				{"mine_board", domain.Selection{Mine: true, BoardID: v.Board.ID}, 21},
				{"rare", domain.Selection{BoardID: v.Rare}, 21},
				{"mine_rare", domain.Selection{BoardID: v.Rare, Mine: true}, 21},
			} {
				query := url.Values{}
				if c.filter.Kind != "" {
					query.Set("kind", c.filter.Kind)
				}
				if c.filter.Mine {
					query.Set("scope", "mine")
				}
				if c.filter.BoardID != uuid.Nil {
					query.Set("boardId", c.filter.BoardID.String())
				}
				if c.filter.BeforeID != uuid.Nil {
					query.Set("cursor", c.filter.Cursor(api.ThreadSummary{Reference: api.Reference{ID: c.filter.BeforeID}, CreatedAt: c.filter.Before}))
				}
				cases = append(cases, performance.PageCase{Name: c.name, Query: query.Encode(), Rows: min(c.rows, domain.PageSize)})
				statement, args := postgres.ListSQLForTest(v.Reader.Account.ID, c.filter)
				if strings.Contains(strings.ToUpper(statement), "OFFSET") {
					t.Fatal("list scans skipped pages")
				}
				var data []byte
				if err := pool.QueryRow(t.Context(), "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "+statement, args...).Scan(&data); err != nil {
					t.Fatal(err)
				}
				var plans []struct{ Plan plan }
				if err := json.Unmarshal(data, &plans); err != nil || len(plans) != 1 {
					t.Fatal("missing plan")
				}
				p := plans[0].Plan
				t.Logf("case=%s rows=%d temp_write=%d shared_hit=%d plan=%s", c.name, p.Rows, p.Writes, p.Hits, p.describe())
				if c.name == "kind_mine_empty" || c.name == "kind_mine" || c.name == "kind" || c.name == "kind_empty" || c.name == "first" || c.name == "deep" || c.name == "mine_rare" || c.name == "mine_board" {
					explainWithoutIndexes(t, pool, c.name, statement, args, p.Rows)
				}
				if c.name == "kind_mine_empty" && p.Hits > 100 {
					t.Fatalf("empty personal filter visited %d blocks", p.Hits)
				}
				if p.Rows != c.rows || p.Writes != 0 {
					t.Fatalf("unexpected page or spill for %s", c.name)
				}
			}
			performance.RunPages(t, cfg, v.Campus, cases)
			compareWriteCost(t, pool, v)
		})
	}
}

// Compare the very same statement in a rollback-only scope. All work is in
// the disposable benchmark database with no other open workload.
func explainWithoutIndexes(t *testing.T, pool *pgxpool.Pool, name, statement string, args []any, want int) {
	ctx := t.Context()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Fatal(err)
		}
	}()
	if _, err := tx.Exec(ctx, "DROP INDEX community.threads_member_feed, community.threads_mine_board, community.threads_feed_kind, community.threads_mine_kind"); err != nil {
		t.Fatal(err)
	}
	var data []byte
	if err := tx.QueryRow(ctx, "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "+statement, args...).Scan(&data); err != nil {
		t.Fatal(err)
	}
	var plans []struct{ Plan plan }
	if json.Unmarshal(data, &plans) != nil || len(plans) != 1 || plans[0].Plan.Rows != want {
		t.Fatal("query output differs without indexes")
	}
	p := plans[0].Plan
	t.Logf("baseline=%s rows=%d temp_write=%d shared_hit=%d plan=%s", name, p.Rows, p.Writes, p.Hits, p.describe())
}
