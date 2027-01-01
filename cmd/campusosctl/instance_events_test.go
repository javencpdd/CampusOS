package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestDeliveryRecoveryCommand(t *testing.T) {
	cfg, pool := fixtures.Instance(t)
	t.Setenv("CAMPUSOS_DATABASE_URL", cfg.DatabaseURL)
	var id string
	err := pool.QueryRow(t.Context(), `WITH event AS (
 INSERT INTO events.outbox(name,schema_version,resource_id,resource_version,correlation_id)
 VALUES ('community.thread.published',1,gen_random_uuid(),1,gen_random_uuid()) RETURNING event_id
 ) INSERT INTO events.deliveries(event_id,consumer,state,generation,attempts,reason)
 SELECT event_id,'local','dead',8,6,'failed' FROM event RETURNING id::text`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	invoke := func(code int, extra ...string) string {
		t.Helper()
		var out bytes.Buffer
		if got := runInstance(append([]string{"deliveries"}, extra...), &out, &out); got != code {
			t.Fatal(got, out.String())
		}
		return out.String()
	}
	if !strings.Contains(invoke(0), id+" local 8 6 failed") {
		t.Fatal("failed task missing")
	}
	invoke(2, "replay", id, "0")
	invoke(1, "replay", id, "7")
	invoke(0, "replay", id, "8")
	invoke(1, "replay", id, "8")
	now := invoke(0)
	if !strings.Contains(now, "local ready 1") || strings.Contains(now, id) {
		t.Fatal(now)
	}
}
