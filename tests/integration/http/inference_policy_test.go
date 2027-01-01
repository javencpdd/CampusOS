package http_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/tests/fixtures"
)

const modelAdmin = "/api/admin/inference"
const modelTrials = modelAdmin + "/trials"
const modelRuns = modelAdmin + "/runs"

func modelSetup(endpoint string) func(*config.Config) {
	return func(c *config.Config) { c.ModelCatalog = fixtures.ModelCatalog(endpoint) }
}
func (b browser) inference(t *testing.T) api.Management {
	t.Helper()
	return response[api.Management](t, b, "GET", modelAdmin, nil, 200)
}
func modelChange(n int64) api.Change { return api.Change{CommandID: uuid.New(), ExpectedRevision: n} }
func (b browser) modelPolicy(t *testing.T) (string, api.Configure) {
	t.Helper()
	v := b.inference(t)
	if len(v.Targets) != 2 {
		t.Fatal("missing catalog")
	}
	target := v.Targets[0]
	return modelAdmin + "/scenes/" + v.Policy.ID.String(), api.Configure{Change: modelChange(v.Policy.Revision),
		Settings: api.Settings{Enabled: true, ProviderID: target.ProviderID, TargetID: target.ID, TargetDigest: target.Digest, Limits: v.Policy.Limits}}
}
func (b browser) trial(t *testing.T, msg string) api.Trial {
	t.Helper()
	p := b.inference(t).Policy
	return api.Trial{Change: modelChange(p.Revision), SceneID: p.SceneID, Prompt: msg, TargetDigest: p.TargetDigest, Confirmed: true}
}
func configureModel(t *testing.T, b browser) {
	t.Helper()
	path, c := b.modelPolicy(t)
	b.request(t, "PUT", path, c, 200)
}

func TestInferenceOffAndInvalidByDefault(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"", "[]", strings.Replace(fixtures.ModelCatalog("https://campus.example/chat"), `"protocol"`, `"credential":"MISSING_8D28","protocol"`, 1)} {
		s := startConfigured(t, func(c *config.Config) { c.ModelCatalog = raw })
		owner := s.owner(t)
		v := owner.inference(t)
		if v.Policy.Enabled || v.Policy.Revision != 1 || v.Available || v.Targets == nil || v.InvalidCatalog != (raw == "[]") || v.Policy.SceneID != api.Scene {
			t.Fatal(v)
		}
		if len(v.Targets) > 0 {
			if v.Targets[0].Ready {
				t.Fatal("missing secret presented as ready")
			}
			path, c := owner.modelPolicy(t)
			owner.request(t, "PUT", path, c, 409)
		}
		owner.request(t, "GET", modelRuns, nil, 200)
		s.signedIn(t, s.data.Reader).request(t, "GET", "/api/boards", nil, 200)
	}
}
func TestInferenceApprovalLimitsAndAudience(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, modelSetup("http://127.0.0.1:1234/private/path"))
	user := s.signedIn(t, s.data.Reader)
	owner := s.owner(t)
	reviewer := s.withReviewer(t, owner)
	scene, in := owner.modelPolicy(t)
	trial := api.Trial{Change: in.Change, SceneID: api.Scene, Prompt: "仅供测试", Confirmed: true, TargetDigest: in.TargetDigest}
	for _, b := range []browser{newBrowser(t, s.root), user} {
		b.request(t, "GET", modelAdmin, nil, 401)
		b.request(t, "PUT", scene, in, 401)
		b.request(t, "POST", modelTrials, trial, 401)
	}
	reviewer.request(t, "POST", modelTrials, trial, 403)
	reviewer.request(t, "GET", modelAdmin, nil, 403)
	reviewer.request(t, "PUT", scene, in, 403)
	reviewer.request(t, "GET", modelRuns, nil, 403)
	for _, invalid := range []func(*api.Configure){
		func(i *api.Configure) { i.DailyLimit = 10001 },
		func(i *api.Configure) { i.PerAdmin = i.DailyLimit + 1 },
		func(i *api.Configure) { i.ConcurrentLimit = 17 },
		func(i *api.Configure) { i.TimeoutSeconds = 21 },
		func(i *api.Configure) { i.OutputTokens = 31 },
		func(i *api.Configure) { i.Enabled = false },
	} {
		bad := in
		invalid(&bad)
		owner.request(t, "PUT", scene, bad, 400)
	}
	owner.request(t, "PUT", scene, struct {
		api.Configure
		Private bool `json:"allowPrivate"`
	}{in, true}, 400)
	bad := in
	bad.TargetDigest = strings.Repeat("0", 64)
	owner.request(t, "PUT", scene, bad, 409)
	bad = in
	bad.OutputTokens = 2048
	owner.request(t, "PUT", scene, bad, 409)
	in.PerAdmin = 4
	if result := simultaneous(t, owner, "PUT", scene, in, in); !slices.Equal(result, []int{200, 200}) {
		t.Fatal(result)
	}
	v := owner.inference(t)
	if v.Policy.Revision != 2 || !v.Available || v.Used != 0 || v.Unresolved != 0 || v.Day == "" || v.Remaining != 4 {
		t.Fatal(v)
	}
	in.PerAdmin++
	owner.request(t, "PUT", scene, in, 409)
	raw, _ := owner.request(t, "GET", modelAdmin, nil, 200)
	if bytes.Contains(raw, []byte("private/path")) || bytes.Contains(raw, []byte("credential")) || bytes.Contains(raw, []byte("allowPrivate")) {
		t.Fatal("leaked operator settings")
	}
	s.exec(t, "UPDATE inference.admin_scenes SET target_digest=repeat('1',64)")
	if owner.inference(t).Available {
		t.Fatal("catalog drift")
	}
	owner.request(t, "POST", modelTrials, owner.trial(t, "测试目录变化"), 503)
	_, off := owner.modelPolicy(t)
	off.Settings = api.Settings{Limits: in.Limits}
	owner.request(t, "PUT", scene, off, 200)
}

func TestInferenceReviewUnknownResults(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, modelSetup("http://127.0.0.1:1234/local"))
	owner := s.owner(t)
	configureModel(t, owner)
	s.exec(t, `INSERT INTO inference.admin_runs(command_id,admin_id,scene_revision,model_id,target_digest,provider_id,scene_id,day_utc,state,
 reason,input_bytes,output_tokens,created_at,expires_at,sent_at,finished_at)
 SELECT gen_random_uuid(),$1,revision,model_id,target_digest,provider_id,scene_id,(now() AT TIME ZONE 'UTC')::date-(n=1)::int,'unknown',
 'timeout',43,512,now()-n*interval '1 minute',now(),now()-n*interval '1 minute',now()
 FROM inference.admin_scenes CROSS JOIN generate_series(1,21) n`, s.data.Admin.Account.ID)
	v := owner.inference(t)
	if v.Used != 20 || v.Unresolved != 21 || v.Running != 0 || v.Remaining != 0 {
		t.Fatal(v)
	}
	owner.request(t, "GET", modelRuns+"?view=other", nil, 400)
	page := response[api.Page](t, owner, "GET", modelRuns+"?view=open", nil, 200)
	if len(page.Items) != 20 || page.NextCursor == "" {
		t.Fatal("missing page")
	}
	owner.request(t, "GET", modelRuns+"?cursor="+page.NextCursor, nil, 400)
	if tail := response[api.Page](t, owner, "GET", modelRuns+"?view=open&cursor="+page.NextCursor, nil, 200); len(tail.Items) != 1 || tail.NextCursor != "" {
		t.Fatal("invalid next page")
	}
	for n := range 3 {
		rec := page.Items[n]
		path := modelRuns + "/" + rec.ID.String() + "/reconcile"
		in := api.Review{Change: modelChange(rec.Revision), Resolution: "unbilled", Reason: "provider-statement", EvidenceID: "INV-101"}
		if n == 2 {
			in.Resolution = "billed"
		}
		bad := in
		bad.EvidenceID = "subject/body?token=x"
		owner.request(t, "POST", path, bad, 400)
		another := in
		another.CommandID = uuid.New()
		if results := simultaneous(t, owner, "POST", path, in, another); !slices.Equal(results, []int{200, 409}) {
			t.Fatal(results)
		}
		if used := owner.inference(t).Used; used != 20-min(n, 1) {
			t.Fatal("wrong UTC day adjustment or duplicate refund", n, used)
		}
	}
	v = owner.inference(t)
	if v.Unresolved != 18 || v.PersonalUsed != 19 {
		t.Fatal(v)
	}
	reviewed := response[api.Page](t, owner, "GET", modelRuns, nil, 200).Items[0]
	if reviewed.ReviewedAt == "" || reviewed.ReviewedBy != s.data.Admin.Account.ID.String() || reviewed.ReviewReason == "" || reviewed.EvidenceID != "INV-101" {
		t.Fatal("missing reconciliation")
	}
}
