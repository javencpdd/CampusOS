package http_test

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/connectors/api"
	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/platform/config"
)

// Exercise a single running graph, including real local workers. No external
// service, DNS name, browser storage or production account is required.
func TestOptionalOutagesKeepLocalPathsAvailable(t *testing.T) {
	var hooks, models, mail atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/published":
			hooks.Add(1)
		case "/model":
			models.Add(1)
		case "/mail":
			mail.Add(1)
		default:
			t.Error("unexpected destination")
		}
		w.WriteHeader(503)
	}))
	t.Cleanup(remote.Close)
	seal := make([]byte, 32)
	rand.Read(seal)
	t.Setenv("CAMPUSOS_WEBHOOK_KEY_LOCAL", rand.Text()+rand.Text())
	t.Setenv("CAMPUSOS_MAIL_TOKEN_LOCAL", rand.Text()+rand.Text())
	t.Setenv("CAMPUSOS_MAIL_SEAL_LOCAL", base64.RawURLEncoding.EncodeToString(seal))
	s := startConfigured(t, func(c *config.Config) {
		c.DisableWorkers = false
		modelSetup(remote.URL + "/model")(c)
		c.WebhookCatalog = fmt.Sprintf(`[{"id":"%s","url":"%s/published","label":"测试","credential":"LOCAL"}]`, uuid.New(), remote.URL)
		c.MailRelay = fmt.Sprintf(`{"url":"%s/mail","credential":"LOCAL","key":"LOCAL","idempotent":true}`, remote.URL)
	})
	admin := s.owner(t)
	user := s.signedIn(t, s.data.Reader)
	group := response[knowledge.Reference](t, admin, "POST", collections, grouping("public"), 201)
	target := response[api.Webhooks](t, admin, "GET", webhooks, nil, 200).Endpoints[0]
	admin.request(t, "PUT", subscriptions, api.Subscribe{
		Change: connectionChange(0), SubscriptionScope: api.SubscriptionScope{Collection: group, EndpointID: target.ID, EndpointDigest: target.Digest},
	}, 200)
	v := response[knowledge.Reference](t, admin, "POST", materials, release(group), 201)
	user.request(t, "POST", verifyContact, identity.VerifyAddress{Address: recoveryAddress, Password: s.data.Reader.Password}, 204)
	wait := func(check func() bool) {
		t.Helper()
		for limit := time.Now().Add(10 * time.Second); time.Now().Before(limit); {
			if check() {
				return
			}
			time.Sleep(80 * time.Millisecond)
		}
		t.Fatal("local workers did not settle")
	}
	wait(func() bool {
		return hooks.Load() == 1 && mail.Load() >= 1 && len(searchFor(t, user, "material", "自习室")) == 1
	})
	ref := searchFor(t, user, "material", "自习室")[0].Source
	if ref.ID != v.ID {
		t.Fatal(ref)
	}
	configureModel(t, admin)
	trial := admin.trial(t, "检查可选服务停机")
	admin.request(t, "POST", modelTrials, trial, 503)
	admin.request(t, "POST", modelTrials, trial, 200)
	if stats := admin.inference(t); stats.Running != 0 || stats.Unresolved != 1 || stats.Used != 1 {
		t.Fatal("outage accounting", stats)
	}
	// Neither local search nor member activity may trigger a second send.
	original := []byte("服务停机期间保留的原件")
	file := user.saveFile(t, "学习安排.txt", original)
	thread := s.thread()
	thread.Title = "期末交流会"
	posted := response[forum.Reference](t, user, "POST", "/api/threads", thread, 201)
	wait(func() bool { return len(searchFor(t, user, "thread", thread.Title)) == 1 })
	current := s.signedIn(t, s.data.Reader)
	current.request(t, "GET", "/api/threads/"+posted.ID.String(), nil, 200)
	current.request(t, "POST", openCitation, ref, 200)
	got, _ := current.request(t, "GET", filePath(file.ID), nil, 200)
	if !bytes.Equal(got, original) || len(searchFor(t, current, "material", "自习室")) != 1 || len(searchFor(t, current, "thread", thread.Title)) != 1 {
		t.Fatal("lost local data")
	}
	pending := response[api.Deliveries](t, admin, "GET", deliveries+"?view=open", nil, 200)
	if len(pending.Items) != 1 || hooks.Load() != 1 || models.Load() != 1 || mail.Load() < 1 || mail.Load() > 3 {
		t.Fatal("incorrect failure isolation")
	}
}
