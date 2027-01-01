// Package trace correlates SQL work with the owning request without recording
// query text, parameters, credentials, resource IDs or user-supplied paths.
package trace

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type requestKey struct{}
type queryKey struct{}

type Request struct {
	ID      string
	queries atomic.Int64
	elapsed atomic.Int64
}

func Start(ctx context.Context) (context.Context, *Request) {
	req := &Request{ID: uuid.NewString()}
	return context.WithValue(ctx, requestKey{}, req), req
}

func (r *Request) SQL() (count int64, elapsed time.Duration) {
	return r.queries.Load(), time.Duration(r.elapsed.Load())
}

type Queries struct{}

func (Queries) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	if ctx.Value(requestKey{}) == nil {
		return ctx
	}
	return context.WithValue(ctx, queryKey{}, time.Now())
}
func (Queries) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	req, ok := ctx.Value(requestKey{}).(*Request)
	start, traced := ctx.Value(queryKey{}).(time.Time)
	if ok && traced {
		req.queries.Add(1)
		req.elapsed.Add(int64(time.Since(start)))
	}
}

// Correlation links the command to the server-assigned request ID. Callers
// without HTTP transport receive an independent reference.
func Correlation(ctx context.Context) uuid.UUID {
	if r, ok := ctx.Value(requestKey{}).(*Request); ok {
		if id, err := uuid.Parse(r.ID); err == nil {
			return id
		}
	}
	return uuid.New()
}
