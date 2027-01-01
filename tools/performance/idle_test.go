package performance

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/internal/domains/assets"
	"github.com/campusos/CampusOS/internal/domains/identity"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/transport/http/server"
	"github.com/campusos/CampusOS/tests/fixtures"
)

// Capture the actual production statements. The instrumented pool is used
// serially in this experiment, never by a running worker.
type capture struct {
	sql  string
	args []any
}

func (c *capture) TraceQueryStart(ctx context.Context, _ *pgx.Conn, in pgx.TraceQueryStartData) context.Context {
	if strings.Contains(in.SQL, "SKIP LOCKED") {
		c.sql = in.SQL
		c.args = append([]any(nil), in.Args...)
	}
	return ctx
}

func (*capture) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func (c *capture) verify(t *testing.T, pool *pgxpool.Pool, index string) {
	t.Helper()
	if c.sql == "" {
		t.Fatal("worker did not check due work")
	}
	var data []byte
	if err := pool.QueryRow(t.Context(), "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "+c.sql, c.args...).Scan(&data); err != nil {
		t.Fatal(err)
	}
	var plans []struct {
		Plan struct {
			Rows   int `json:"Actual Rows"`
			Writes int `json:"Temp Written Blocks"`
			Hits   int `json:"Shared Hit Blocks"`
		}
	}
	if err := json.Unmarshal(data, &plans); err != nil || len(plans) != 1 {
		t.Fatal("missing worker plan")
	}
	plan := plans[0].Plan
	if plan.Rows != 0 || plan.Writes != 0 || !strings.Contains(string(data), `"Index Name": "`+index+`"`) {
		t.Fatalf("unexpected %s idle work plan: %s", index, data)
	}
	t.Logf("idle index=%s rows=%d shared_hit=%d temp_write=%d", index, plan.Rows, plan.Hits, plan.Writes)
	c.sql, c.args = "", nil
}

func TestIdleWork(t *testing.T) {
	if os.Getenv("CAMPUSOS_PERFORMANCE") != "1" {
		t.Skip("run make modular-performance")
	}
	for _, n := range []int{10000, 100000} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			ctx := t.Context()
			cfg, pool := fixtures.Instance(t)
			pc := pool.Config()
			record := &capture{}
			pc.ConnConfig.Tracer = record
			observed, err := pgxpool.NewWithConfig(ctx, pc)
			if err != nil {
				t.Fatal(err)
			}
			defer observed.Close()
			d := db.New(observed)
			volume, err := assets.Connect(ctx, d, cfg.DataDir)
			if err != nil {
				t.Fatal(err)
			}
			files := assets.New(d, identity.New(d), volume, 64<<20)
			for _, statement := range []string{
				`WITH history AS (INSERT INTO events.outbox(name,resource_id,resource_version,correlation_id,schema_version)
 SELECT 'community.reply.published',gen_random_uuid(),1,gen_random_uuid(),1 FROM generate_series(1,$1)
 RETURNING event_id)
 INSERT INTO events.deliveries(event_id,consumer,state,completed_at)
 SELECT event_id,'notifications','done',now() FROM history`,
				`WITH account AS (INSERT INTO assets.quotas(owner_id,capacity) VALUES(gen_random_uuid(),1) RETURNING owner_id)
 INSERT INTO assets.objects(owner_id,name,media_type,size_bytes,state)
 SELECT owner_id,'past.txt','text/plain',1,'gone' FROM account CROSS JOIN generate_series(1,$1)`,
			} {
				tag, err := pool.Exec(ctx, statement, n)
				if err != nil || tag.RowsAffected() != int64(n) {
					t.Fatal(err, tag.RowsAffected())
				}
			}
			if _, err = pool.Exec(ctx, "ANALYZE events.deliveries; ANALYZE assets.objects"); err != nil {
				t.Fatal(err)
			}
			sample(t, "idle_events", func() time.Duration {
				start := time.Now()
				_, err := events.Claim(ctx, d, "notifications")
				if !errors.Is(err, events.ErrEmpty) {
					t.Fatal("queue was not empty", err)
				}
				return time.Since(start)
			})
			record.verify(t, pool, "deliveries_due")
			sample(t, "idle_assets", func() time.Duration {
				start := time.Now()
				worked, err := files.Sweep(ctx)
				if err != nil || worked {
					t.Fatal("assets were due", err)
				}
				return time.Since(start)
			})
			record.verify(t, pool, "object_cleanup_due")
			externalIdle(t, n, pool, d, record)

			mux := http.NewServeMux()
			server.Probes(mux, cfg.ProbeTimeout, observed.Ping)
			endpoint := httptest.NewServer(mux)
			defer endpoint.Close()
			client := endpoint.Client()
			client.Timeout = cfg.ProbeTimeout * 2
			sample(t, "readyz", func() time.Duration {
				start := time.Now()
				r, err := client.Get(endpoint.URL + "/readyz")
				if err != nil {
					t.Fatal(err)
				}
				r.Body.Close()
				if r.StatusCode != 204 {
					t.Fatal(r.StatusCode)
				}
				return time.Since(start)
			})
		})
	}
}
