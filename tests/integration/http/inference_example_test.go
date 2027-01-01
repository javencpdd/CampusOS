package http_test

import (
	"bufio"
	"context"
	"io"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/platform/config"
)

// Use exactly the command an administrator can run. The child receives no
// database or service credentials, and listens only on an ephemeral loopback port.
func localExample(t *testing.T) string {
	t.Helper()
	ctx, stop := context.WithTimeout(t.Context(), time.Minute)
	cmd := exec.CommandContext(ctx, "python3", "-I", "-B", "../../../contracts/inference/admin/mock_provider.py", "--port", "0")
	cmd.Env = []string{"LANG=C.UTF-8"}
	out, err := cmd.StdoutPipe()
	if err != nil {
		stop()
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		stop()
		t.Fatal(err)
	}
	reader := bufio.NewReader(out)
	t.Cleanup(func() {
		stop()
		report, err := io.ReadAll(reader)
		_ = cmd.Wait()
		if err != nil || string(report) != "HTTP 200\n" {
			t.Error("expected exactly one confirmed request and no private log entries")
		}
	})
	line, err := reader.ReadString('\n')
	catalog, ok := strings.CutPrefix(strings.TrimSpace(line), "CAMPUSOS_MODEL_CATALOG=")
	if err != nil || !ok {
		t.Fatal("local example did not return its catalog")
	}
	return catalog
}

func TestInferenceLocalExample(t *testing.T) {
	s := startConfigured(t, func(c *config.Config) { c.ModelCatalog = localExample(t) })
	admin := s.owner(t)
	v := admin.inference(t)
	if len(v.Targets) != 1 || v.Available || v.Policy.Enabled {
		t.Fatal("expected one inactive model")
	}
	target := v.Targets[0]
	if !target.Ready || target.Authenticated || !strings.HasPrefix(target.Origin, "http://127.0.0.1:") || target.ID != "local-draft" {
		t.Fatal("the local example must be ready without an API key")
	}
	change := api.Configure{Change: modelChange(v.Policy.Revision),
		Settings: api.Settings{Enabled: true, ProviderID: target.ProviderID, TargetID: target.ID,
			TargetDigest: target.Digest, Limits: v.Policy.Limits}}
	change.OutputTokens = 512
	admin.request(t, "PUT", modelAdmin+"/scenes/"+v.Policy.ID.String(), change, 200)
	trial := admin.trial(t, "把这句话改得简短一些。周末开放时间暂定为上午九点。")
	trial.Confirmed = false
	admin.request(t, "POST", modelTrials, trial, 400)
	if v := admin.inference(t); v.Used != 0 || !v.Available {
		t.Fatal("unconfirmed trial consumed the allowance")
	}
	trial.Confirmed = true
	answer := response[api.Result](t, admin, "POST", modelTrials, trial, 200)
	if answer.State != "completed" || answer.Replay || answer.Text != "周末暂定上午九点开放。" {
		t.Fatal("local example result does not match the published instructions")
	}
	replay := response[api.Result](t, admin, "POST", modelTrials, trial, 200)
	if replay.ID != answer.ID || !replay.Replay || replay.Text != "" || admin.inference(t).Used != 1 {
		t.Fatal("command replay repeated the trial or disclosed the answer")
	}
}
