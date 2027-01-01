package performance

import (
	"context"
	"errors"
	"testing"
	"time"

	pgxpool "github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/internal/connectors"
	"github.com/campusos/CampusOS/internal/domains/identity"
	"github.com/campusos/CampusOS/internal/domains/inference"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
)

// Measure actual claim/recovery statements against completed history only.
// No endpoints or credentials are configured in this installation.
func externalIdle(t *testing.T, n int, pool *pgxpool.Pool, d *db.Database, record *capture) {
	t.Helper()
	ctx := t.Context()
	for _, sql := range []string{
		`WITH s AS (INSERT INTO connectors.subscriptions(endpoint_id,endpoint_digest,collection_id,collection_revision,idempotent)
   VALUES(gen_random_uuid(),repeat('a',64),gen_random_uuid(),1,false) RETURNING *)
   INSERT INTO connectors.deliveries(subscription_id,subscription_revision,endpoint_id,endpoint_digest,idempotent,event_id,occurred_at,
      collection_id,collection_revision,material_id,material_revision,state,attempts)
   SELECT id,revision,endpoint_id,endpoint_digest,idempotent,gen_random_uuid(),now(),collection_id,collection_revision,gen_random_uuid(),1,'sent',1
   FROM s CROSS JOIN generate_series(1,$1)`,
		`INSERT INTO connectors.mail_queue(id,relay_digest,state,attempts,expires_at)
   SELECT gen_random_uuid(),repeat('d',64),'accepted',1,now()-interval '1 hour' FROM generate_series(1,$1)`,
		`INSERT INTO inference.admin_runs(command_id,admin_id,scene_revision,model_id,target_digest,provider_id,scene_id,day_utc,state,
    input_bytes,output_tokens,created_at,expires_at,sent_at,finished_at)
   SELECT gen_random_uuid(),gen_random_uuid(),1,'archive',repeat('b',64),'campus','admin.manual-draft',current_date-1,'completed',
    100,512,now()-interval '1 day',now()-interval '23 hours',now()-interval '1 day',now()-interval '23 hours' FROM generate_series(1,$1)`,
	} {
		tag, err := pool.Exec(ctx, sql, n)
		if err != nil || tag.RowsAffected() != int64(n) {
			t.Fatal("seed history", err, tag.RowsAffected())
		}
	}
	if _, err := pool.Exec(ctx, "ANALYZE connectors.mail_queue; ANALYZE connectors.deliveries; ANALYZE inference.admin_runs"); err != nil {
		t.Fatal(err)
	}
	accounts := identity.New(d)
	links, err := connectors.New(d, accounts, nil, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	models, err := inference.New(d, accounts, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, index string
		run         func(context.Context) error
		empty       error
	}{
		{"webhook", "deliveries_due", links.Dispatch, events.ErrEmpty},
		{"mail", "mail_due", links.DispatchMail, events.ErrEmpty},
		{"inference", "admin_runs_active", models.Recover, nil},
	} {
		sample(t, "idle_"+test.name, func() time.Duration {
			start := time.Now()
			if err := test.run(ctx); !errors.Is(err, test.empty) {
				t.Fatal(test.name, err)
			}
			return time.Since(start)
		})
		record.verify(t, pool, test.index)
	}
}
