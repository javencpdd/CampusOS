package http_test

import (
	"bytes"
	"crypto/rand"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/tests/fixtures"
)

const modelReply = `{"choices":[{"message":{"role":"assistant","content":"试用结果 <script>text</script>"},"finish_reason":"stop"}]}`

func TestInferenceOneManualRequestAndNoContentStorage(t *testing.T) {
	secret := rand.Text()
	t.Setenv("CAMPUSOS_MODEL_TOKEN_LOCAL_TEST", secret)
	var calls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		data, _ := io.ReadAll(r.Body)
		if r.Header.Get("Authorization") != "Bearer "+secret || r.Header.Get("Cookie") != "" || r.Header.Get("Idempotency-Key") == "" || r.URL.Path != "/private" ||
			string(data) != `{"model":"edition-one","messages":[{"role":"user","content":"单次输入 3492"}],"max_tokens":512,"stream":false}` {
			t.Error("unexpected outbound headers or payload")
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, modelReply)
	}))
	defer remote.Close()
	s := startConfigured(t, func(c *config.Config) {
		c.ModelCatalog = strings.Replace(fixtures.ModelCatalog(remote.URL+"/private"), `"protocol"`, `"credential":"LOCAL_TEST","protocol"`, 1)
	})
	b := s.owner(t)
	path, policy := b.modelPolicy(t)
	policy.PerAdmin = 1
	b.request(t, "PUT", path, policy, 200)
	in := b.trial(t, "单次输入 3492")
	bad := in
	bad.Confirmed = false
	b.request(t, "POST", modelTrials, bad, 400)
	bad = in
	bad.SceneID = "other"
	b.request(t, "POST", modelTrials, bad, 400)
	bad = in
	bad.Prompt = strings.Repeat("x", 2001)
	b.request(t, "POST", modelTrials, bad, 400)
	for _, prompt := range []string{"cosd1_example", "Bearer CoSA1_example", "请\u202e检查"} {
		bad = in
		bad.Prompt = prompt
		b.request(t, "POST", modelTrials, bad, 400)
	}
	if b.inference(t).Used != 0 {
		t.Fatal("invalid trial consumed a reservation")
	}
	bad = in
	bad.ExpectedRevision--
	b.request(t, "POST", modelTrials, bad, 409)
	b.request(t, "POST", modelTrials, struct {
		api.Trial
		Sources []string `json:"sources"`
	}{in, []string{"private"}}, 400)
	if calls.Load() != 0 {
		t.Fatal("unexpected dispatch before confirmation")
	}
	answer := response[api.Result](t, b, "POST", modelTrials, in, 200)
	if answer.Replay || answer.Text != "试用结果 <script>text</script>" || answer.State != "completed" {
		t.Fatal("missing trial answer")
	}
	again := response[api.Result](t, b, "POST", modelTrials, in, 200)
	if !again.Replay || again.ID != answer.ID || again.Text != "" || again.State != "completed" {
		t.Fatal("replayed result body")
	}
	in.CommandID = uuid.New()
	b.request(t, "POST", modelTrials, in, 429)
	if calls.Load() != 1 {
		t.Fatal("retried execution")
	}
	var stored string
	if err := s.pool.QueryRow(t.Context(), `SELECT concat(
 (SELECT json_agg(r) FROM inference.admin_runs r),
 (SELECT json_agg(a) FROM audit.entries a),
 (SELECT json_agg(c) FROM commands.receipts c),
 (SELECT json_agg(e) FROM events.outbox e))`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{modelAdmin, modelRuns} {
		data, _ := b.request(t, "GET", path, nil, 200)
		for _, private := range []string{secret, "LOCAL_TEST", "/private", in.Prompt, "试用结果"} {
			if strings.Contains(stored, private) || bytes.Contains(data, []byte(private)) {
				t.Fatal("retained or exposed sensitive input")
			}
		}
	}
}

func TestInferenceAmbiguousReplyRetainsOneReservation(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"first-value","content":"second-value"},"finish_reason":"stop"}]}`)
	}))
	defer remote.Close()
	s := startConfigured(t, modelSetup(remote.URL))
	admin := s.owner(t)
	configureModel(t, admin)
	trial := admin.trial(t, "仅限一次的输入")
	raw, _ := admin.request(t, "POST", modelTrials, trial, 503)
	if !bytes.Contains(raw, []byte("generation_unconfirmed")) || bytes.Contains(raw, []byte("-value")) {
		t.Fatal("unverified result must be withheld")
	}
	result := response[api.Result](t, admin, "POST", modelTrials, trial, 200)
	v := admin.inference(t)
	if result.State != "unknown" || !result.Replay || result.Text != "" || v.Used != 1 ||
		v.Unresolved != 1 || v.Running != 0 || calls.Load() != 1 {
		t.Fatal("an ambiguous reply must not release, replay or repeat the trial")
	}
	runs := response[api.Page](t, admin, "GET", modelRuns+"?view=open", nil, 200)
	if len(runs.Items) != 1 || runs.Items[0].ID != result.ID {
		t.Fatal("missing pending run")
	}
	path := modelRuns + "/" + result.ID.String() + "/reconcile"
	review := api.Review{Change: modelChange(runs.Items[0].Revision), Resolution: "unbilled", Reason: "gateway-receipt", EvidenceID: "FIXTURE-003"}
	admin.request(t, "POST", path, review, 200)
	if v = admin.inference(t); v.Used != 0 || v.Unresolved != 0 || calls.Load() != 1 {
		t.Fatal("expected exactly one verified refund")
	}
}

func TestInferenceConcurrencyRevocationAndTimeout(t *testing.T) {
	for _, mode := range []string{"revoke", "disable", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			started := make(chan struct{}, 2)
			release := make(chan struct{})
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				_, _ = io.ReadAll(r.Body)
				started <- struct{}{}
				select {
				case <-release:
				case <-r.Context().Done():
				case <-time.After(8 * time.Second):
				}
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, modelReply)
			}))
			defer remote.Close()
			defer close(release)
			s := startConfigured(t, modelSetup(remote.URL))
			b := s.owner(t)
			path, p := b.modelPolicy(t)
			p.ConcurrentLimit = 1
			if mode == "timeout" {
				p.TimeoutSeconds = 1
			}
			b.request(t, "PUT", path, p, 200)
			in := b.trial(t, "并发测试")
			status := sendCommand(t, b, "POST", modelTrials, in, nil)
			select {
			case <-started:
			case <-time.After(6 * time.Second):
				t.Fatal("provider not called")
			}
			old := response[api.Result](t, b, "POST", modelTrials, in, 200)
			if !old.Replay || old.State != "sending" || old.Text != "" {
				t.Fatal("in-flight trial repeated")
			}
			other := in
			other.CommandID = uuid.New()
			b.request(t, "POST", modelTrials, other, 429)
			expected := 409
			switch mode {
			case "revoke":
				s.exec(t, `UPDATE identity.role_bindings SET active=false WHERE role='owner'`)
			case "disable":
				b.request(t, "PUT", path, api.Configure{Change: modelChange(2), Settings: api.Settings{Limits: p.Limits}}, 200)
			case "timeout":
				expected = 503
			}
			if got := <-status; got != expected {
				t.Fatalf("got %d want %d", got, expected)
			}
			var state string
			if err := s.pool.QueryRow(t.Context(), `SELECT state FROM inference.admin_runs WHERE id=$1`, old.ID).Scan(&state); err != nil || state != "unknown" || calls.Load() != 1 {
				t.Fatal(err, state, calls.Load())
			}
		})
	}
}

func TestInferenceRestartRecoversAndInvalidatesChangedDestination(t *testing.T) {
	cfg, pool := fixtures.Instance(t)
	data, err := fixtures.Seed(t.Context(), db.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	cfg.DisableWorkers = true
	command := uuid.New()
	for n, url := range []string{"http://127.0.0.1:8123/one", "http://127.0.0.1:8123/two", "http://127.0.0.1:8123/one"} {
		func() {
			cfg.ModelCatalog = fixtures.ModelCatalog(url)
			srv, err := app.Start(t.Context(), cfg)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := srv.Stop(); err != nil {
					t.Error(err)
				}
			}()
			s := instance{"http://" + srv.Addr().String(), pool, data}
			b := s.owner(t)
			if n == 0 {
				configureModel(t, b)
				s.exec(t, `INSERT INTO inference.admin_runs(command_id,admin_id,scene_revision,model_id,target_digest,provider_id,scene_id,day_utc,state,
      input_bytes,output_tokens,expires_at,sent_at)
      SELECT CASE WHEN state='sending' THEN $2::uuid ELSE gen_random_uuid() END,$1,revision,model_id,target_digest,provider_id,scene_id,(now() AT TIME ZONE 'UTC')::date,state,
      10,512,now()+interval '2 minutes',CASE WHEN state='sending' THEN now() END
      FROM inference.admin_scenes CROSS JOIN (VALUES('reserved'),('sending')) t(state)`, data.Admin.Account.ID, command)
				return
			}
			v := b.inference(t)
			if v.Available || v.Policy.Enabled || v.Running != 0 || v.Unresolved != 1 || v.Used != 1 || v.Policy.Revision != 3 {
				t.Fatal("dangling approval or quota", v)
			}
			in := b.trial(t, "不得重复发送")
			in.CommandID = command
			old := response[api.Result](t, b, "POST", modelTrials, in, 200)
			if !old.Replay || old.State != "unknown" || old.Text != "" {
				t.Fatal(old)
			}
		}()
	}
}
