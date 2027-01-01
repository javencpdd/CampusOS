package http_test

import (
	"errors"
	"net/http"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/platform/events"
)

func TestWebhookUnknownRequiresReview(t *testing.T) {
	h := hookInstance(t, false, func(w http.ResponseWriter, _ *http.Request, _ hookRequest) {
		// The receiver may have processed the request just before the connection died.
		panic(http.ErrAbortHandler)
	})
	h.approve(t)
	h.publish(t)
	h.dispatch(t)
	h.due(t)
	if err := h.connector.Dispatch(t.Context()); !errors.Is(err, events.ErrEmpty) {
		t.Fatal("retried ambiguous operation", err)
	}
	open := deliveries + "?view=open"
	b := h.owner
	rows := response[api.Deliveries](t, b, "GET", open, nil, 200).Items
	if len(rows) != 1 || rows[0].State != "unknown" || rows[0].Reason != "unconfirmed" || len(rows[0].History) != 1 || h.calls.Load() != 1 {
		t.Fatal(rows)
	}
	j := rows[0]
	url := deliveries + "/" + j.ID.String()
	in := api.Review{Change: connectionChange(j.Revision), Resolution: "resend"}
	b.request(t, "PUT", url, in, 400)
	in.Resolution = "processed"
	review := in
	review.Change = connectionChange(j.Revision)
	review.Resolution = "absent"
	if got := simultaneous(t, b, "PUT", url, in, review); !slices.Equal(got, []int{200, 409}) {
		t.Fatal(got)
	}
	observed := h.history(t)[0]
	if observed.Resolution == "absent" {
		in = review
	}
	v := response[api.Reference](t, b, "PUT", url, in, 200)
	if observed.Resolution != in.Resolution || v != observed.Reference || v.Revision != j.Revision+1 || h.calls.Load() != 1 {
		t.Fatal(observed)
	}
	if rows := response[api.Deliveries](t, b, "GET", open, nil, 200).Items; len(rows) != 0 {
		t.Fatal(rows)
	}
}

func waitStarted(t *testing.T, started <-chan struct{}) {
	t.Helper()
	select {
	case <-started:
	case <-time.After(4 * time.Second):
		t.Fatal("receiver not reached")
	}
}

func TestWebhookLeaseFencesLateConfirmation(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var attempt atomic.Int32
	h := hookInstance(t, true, func(w http.ResponseWriter, r *http.Request, v hookRequest) {
		if attempt.Add(1) == 1 {
			close(started)
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
			w.WriteHeader(200)
			return
		}
		w.WriteHeader(202)
	})
	h.approve(t)
	h.publish(t)
	done := make(chan error, 1)
	go func() { done <- h.connector.Dispatch(t.Context()) }()
	waitStarted(t, started)
	if err := h.connector.Dispatch(t.Context()); !errors.Is(err, events.ErrEmpty) {
		t.Fatal("concurrent claim", err)
	}
	h.due(t)
	h.dispatch(t) // Reconcile generation one, no network request.
	if calls := h.calls.Load(); calls != 1 {
		t.Fatal(calls)
	}
	h.due(t)
	h.dispatch(t)
	close(release)
	if err := <-done; !errors.Is(err, events.ErrStale) {
		t.Fatal(err)
	}
	job := h.history(t)[0]
	if job.State != "sent" || len(job.History) != 2 || job.History[0].Result != "expired" || job.History[1].HTTPStatus != 202 || h.calls.Load() != 2 {
		t.Fatal(job)
	}
}

func TestWebhookStopsWhileInFlight(t *testing.T) {
	started, stopped := make(chan struct{}), make(chan struct{})
	h := hookInstance(t, false, func(w http.ResponseWriter, r *http.Request, _ hookRequest) {
		close(started)
		select {
		case <-r.Context().Done():
			close(stopped)
		case <-time.After(5 * time.Second):
			w.WriteHeader(504)
		}
	})
	sub := h.approve(t)
	h.publish(t)
	done := make(chan error, 1)
	go func() { done <- h.connector.Dispatch(t.Context()) }()
	waitStarted(t, started)
	h.owner.request(t, "POST", subscriptions+"/"+sub.ID.String()+"/disable", connectionChange(sub.Revision), 200)
	waitStarted(t, stopped)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	job := h.history(t)[0]
	if job.State != "unknown" || job.Reason != "interrupted" || h.calls.Load() != 1 {
		t.Fatal(job)
	}
}

func TestWebhookBoundedAttempts(t *testing.T) {
	h := hookInstance(t, true, func(w http.ResponseWriter, _ *http.Request, _ hookRequest) { w.WriteHeader(429) })
	h.approve(t)
	h.publish(t)
	for range 3 {
		h.dispatch(t)
		h.due(t)
	}
	if err := h.connector.Dispatch(t.Context()); !errors.Is(err, events.ErrEmpty) {
		t.Fatal(err)
	}
	job := h.history(t)[0]
	if job.State != "unknown" || len(job.History) != 3 || h.calls.Load() != 3 {
		t.Fatal(job)
	}
	for i, v := range job.History {
		if v.Generation != i+1 || v.HTTPStatus != 429 || v.Result != "status" {
			t.Fatal(v)
		}
	}
}
