package http_test

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/connectors"
	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/domains/community"
	"github.com/campusos/CampusOS/internal/domains/identity"
	school "github.com/campusos/CampusOS/internal/domains/knowledge"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
)

const (
	webhooks      = connections + "/webhooks"
	subscriptions = connections + "/subscriptions"
	deliveries    = connections + "/deliveries"
)

type hookRequest struct {
	idempotent bool
	id         uuid.UUID
	payload    []byte
}

type hookFixture struct {
	instance
	owner     browser
	connector *connectors.Module
	setup     api.Subscribe
	raw       string
	calls     atomic.Int32
}

func hookInstance(t *testing.T, safe bool, receive func(http.ResponseWriter, *http.Request, hookRequest)) *hookFixture {
	t.Helper()
	var h hookFixture
	ready := make(chan struct{})
	key := rand.Text() + rand.Text()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-ready
		h.calls.Add(1)
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		id := r.Header.Get("X-CampusOS-Delivery")
		stamp := r.Header.Get("X-CampusOS-Timestamp")
		mac := hmac.New(sha256.New, []byte(key))
		mac.Write([]byte(stamp + "." + id + "."))
		mac.Write(raw)
		expected := "v1=" + hex.EncodeToString(mac.Sum(nil))
		when, err := strconv.ParseInt(stamp, 10, 64)
		if err != nil || when < time.Now().Add(-time.Minute).Unix() || when > time.Now().Add(time.Minute).Unix() || r.Header.Get("X-CampusOS-Signature") != expected ||
			r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" || r.Method != "POST" || r.URL.Path != "/published" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("incorrect signature or destination")
		}
		var payload api.Publication
		d := json.NewDecoder(bytes.NewReader(raw))
		d.DisallowUnknownFields()
		if d.Decode(&payload) != nil || payload.DeliveryID == uuid.Nil || id != payload.DeliveryID.String() || payload.Version != 1 || payload.Name != "knowledge.material.published" ||
			payload.EventID == uuid.Nil || payload.OccurredAt.IsZero() || payload.Collection != h.setup.Collection || bytes.Contains(raw, []byte("图书馆")) || bytes.Contains(raw, []byte("自习室")) || bytes.Contains(raw, []byte(key)) {
			t.Error("unexpected payload")
		}
		keyHeader := r.Header.Get("Idempotency-Key")
		if (safe && keyHeader != id) || (!safe && keyHeader != "") {
			t.Error("wrong idempotency request")
		}
		receive(w, r, hookRequest{safe, payload.DeliveryID, raw})
	}))
	t.Cleanup(site.Close)
	h.raw = fmt.Sprintf(`[{"id":"%s","label":"图书馆通知","url":"%s/published","credential":"FIXTURE","idempotent":%t}]`, uuid.New(), site.URL, safe)
	t.Setenv("CAMPUSOS_WEBHOOK_KEY_FIXTURE", key)
	h.instance = startConfigured(t, func(c *config.Config) { pause(c); c.WebhookCatalog = h.raw })
	h.owner = h.instance.owner(t)
	group := response[knowledge.Reference](t, h.owner, "POST", collections, grouping("public"), 201)
	raw, _ := h.owner.request(t, "GET", webhooks, nil, 200)
	var view api.Webhooks
	if err := json.Unmarshal(raw, &view); err != nil || bytes.Contains(raw, []byte(key)) || bytes.Contains(raw, []byte("FIXTURE")) || len(view.Endpoints) != 1 || view.Subscriptions == nil || len(view.Collections) != 1 {
		t.Fatal("invalid webhook directory", err)
	}
	target := view.Endpoints[0]
	h.setup = api.Subscribe{Change: connectionChange(0), SubscriptionScope: api.SubscriptionScope{Collection: group, EndpointID: target.ID, EndpointDigest: target.Digest}}
	close(ready)
	h.connector = h.build(t, h.raw)
	return &h
}

func (h *hookFixture) build(t *testing.T, raw string) *connectors.Module {
	t.Helper()
	d := db.New(h.pool)
	a := identity.New(d)
	machines, err := identity.LoadMachines("")
	if err != nil {
		t.Fatal(err)
	}
	c, err := connectors.New(d, a, machines, school.New(d, a, community.New(d, a), nil), raw, "")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func (h *hookFixture) approve(t *testing.T) api.Reference {
	t.Helper()
	return response[api.Reference](t, h.owner, "PUT", subscriptions, h.setup, 200)
}

func (h *hookFixture) stage(t *testing.T) {
	t.Helper()
	for range 100 {
		err := h.connector.Worker().Once(t.Context())
		if errors.Is(err, events.ErrEmpty) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("unbounded event backlog")
}

func (h *hookFixture) publish(t *testing.T) knowledge.Reference {
	t.Helper()
	v := response[knowledge.Reference](t, h.owner, "POST", materials, release(h.setup.Collection), 201)
	h.stage(t)
	return v
}

func (h *hookFixture) dispatch(t *testing.T) {
	t.Helper()
	if err := h.connector.Dispatch(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func (h *hookFixture) history(t *testing.T) []api.Delivery {
	t.Helper()
	return response[api.Deliveries](t, h.owner, "GET", deliveries, nil, 200).Items
}

func (h *hookFixture) due(t *testing.T) {
	h.exec(t, `UPDATE connectors.deliveries SET available_at=clock_timestamp() WHERE state IN ('sending','retry')`)
}

func TestWebhookSelectionAndIdempotentRetry(t *testing.T) {
	copies := make(chan hookRequest, 3)
	h := hookInstance(t, true, func(w http.ResponseWriter, _ *http.Request, v hookRequest) {
		copies <- v
		if len(copies) == 1 {
			w.WriteHeader(503)
		} else {
			w.WriteHeader(204)
		}
	})
	b := h.owner
	reviewer := h.withReviewer(t, b)
	reviewer.request(t, "GET", webhooks, nil, 403)
	reviewer.request(t, "PUT", subscriptions, h.setup, 403)
	reviewer.request(t, "GET", deliveries, nil, 403)
	bad := h.setup
	bad.EndpointDigest = "missing"
	b.request(t, "PUT", subscriptions, bad, 409)
	private := grouping("campus")
	private.Name = "校园内"
	bad = h.setup
	bad.Collection = response[knowledge.Reference](t, b, "POST", collections, private, 201)
	b.request(t, "PUT", subscriptions, bad, 404)
	b.request(t, "POST", materials, release(h.setup.Collection), 201)
	sub := h.approve(t)
	if got := h.approve(t); got != sub {
		t.Fatal(got)
	}
	in := release(h.setup.Collection)
	in.Action = "draft"
	b.request(t, "POST", materials, in, 201)
	b.request(t, "POST", materials, release(bad.Collection), 201)
	v := h.publish(t)
	if h.calls.Load() != 0 {
		t.Fatal("network access in local transaction")
	}
	h.exec(t, `UPDATE events.deliveries SET state='ready',completed_at=NULL,available_at=clock_timestamp() WHERE consumer='connectors'`)
	h.stage(t)
	rows := h.history(t)
	if len(rows) != 1 || rows[0].Subscription != sub || rows[0].Material != v || rows[0].State != "pending" || rows[0].History == nil {
		t.Fatal(rows)
	}
	h.dispatch(t)
	job := h.history(t)[0]
	if job.State != "retry" || len(job.History) != 1 || job.History[0].HTTPStatus != 503 {
		t.Fatal(job)
	}
	h.due(t)
	h.dispatch(t)
	job = h.history(t)[0]
	if job.State != "sent" || len(job.History) != 2 || job.History[1].HTTPStatus != 204 || len(copies) != 2 {
		t.Fatal(job)
	}
	first, second := <-copies, <-copies
	if first.id != second.id || first.id != job.ID || !bytes.Equal(first.payload, second.payload) {
		t.Fatal("unstable retry identity")
	}
	if err := h.connector.Dispatch(t.Context()); !errors.Is(err, events.ErrEmpty) {
		t.Fatal(err)
	}
}

func TestWebhookScopeChangeBeforeSend(t *testing.T) {
	h := hookInstance(t, false, func(http.ResponseWriter, *http.Request, hookRequest) { t.Error("unexpected send") })
	b := h.owner
	sub := h.approve(t)
	v := h.publish(t)
	b.request(t, "POST", materials+"/"+v.ID.String()+"/withdraw", knowledge.Withdraw{Change: libraryChange(1), Collection: h.setup.Collection}, 200)
	h.dispatch(t)
	h.publish(t)
	rotated := h.build(t, strings.Replace(h.raw, "图书馆通知", "新通知", 1))
	if err := rotated.Dispatch(t.Context()); err != nil {
		t.Fatal(err)
	}
	h.publish(t)
	b.request(t, "POST", subscriptions+"/"+sub.ID.String()+"/disable", connectionChange(sub.Revision), 200)
	h.dispatch(t)
	rows := h.history(t)
	if len(rows) != 3 {
		t.Fatal(rows)
	}
	for _, job := range rows {
		if job.State != "skipped" || job.Reason != "inactive" || len(job.History) != 0 {
			t.Fatal(job)
		}
	}
	if h.calls.Load() != 0 {
		t.Fatal("sent stale notice")
	}
}
