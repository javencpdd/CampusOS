package trace

import (
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestQueryAttribution(t *testing.T) {
	ctx, first := Start(t.Context())
	_, other := Start(t.Context())
	tracer := Queries{}
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			query := tracer.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{})
			tracer.TraceQueryEnd(query, nil, pgx.TraceQueryEndData{})
		})
	}
	group.Wait()
	if total, _ := first.SQL(); total != 4 {
		t.Errorf("query total %d", total)
	}
	if total, _ := other.SQL(); total != 0 || first.ID == other.ID {
		t.Fatal("mixed requests")
	}
}
