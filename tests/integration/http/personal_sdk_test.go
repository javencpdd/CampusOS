package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

// Real-site black box. Only this harness creates the Web session. The external
// tool receives no cookie, database environment or machine credentials.
func TestPersonalSDK(t *testing.T) {
	if os.Getenv("CAMPUSOS_RUN_PERSONAL_SDK") != "1" {
		t.Skip("make personal-check runs the Python and .NET clients")
	}
	s := startConfigured(t, pause)
	// Both scenarios run in one short burst on a disposable site. Leave the
	// default policy and the separate rate-limit tests untouched.
	configurePersonal(t, s.owner(t), true, func(b *api.PersonalBudget) { b.Writes = 120 })
	author := s.signedIn(t, s.data.Author)
	author.request(t, "POST", "/api/threads", forum.NewThread{CommandID: uuid.New(), BoardID: s.data.Board.ID, Title: "周末安排", Body: "自习室开放", Visibility: forum.Members, Tags: []string{"校园"}}, 201)
	s.drainIndex(t)
	auth := fileGrant()
	auth.Scopes = append(auth.Scopes, api.CampusRead, api.MineRead, api.MineWrite, api.ProfileRead, api.ProfileWrite)
	auth.Resources.Boards.IDs = []uuid.UUID{s.data.Board.ID}
	auth.Resources.CreatePosts = true
	python, _ := personalDevice(t, author, s.data.Author, auth)
	input, err := json.Marshal(map[string]string{"origin": s.root, "key": python.Key, "scenario": "disposable-personal-v1"})
	if err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs("../../../contracts/http/examples/personal-v1/access_check.py")
	if err != nil {
		t.Fatal(err)
	}
	runPersonalCommand(t, []string{"python3", "-I", "-B", script}, "PERSONAL_SCOPE_OK calls=54 rejected=26", input, python.Key)
	if items := response[api.Devices](t, author, "GET", devicesPath, nil, 200).Items; len(items) != 1 || items[0].Active {
		t.Fatal("Python scenario did not revoke its device")
	}
	secret, _ := personalDevice(t, author, s.data.Author, auth)
	fixture, err := json.Marshal(map[string]string{"origin": s.root, "key": secret.Key})
	if err != nil {
		t.Fatal(err)
	}
	runPersonalTool(t, "sdk/personal-api/dotnet/Walkthrough/bin/Release/net10.0/Walkthrough.dll", "--fixture", "PERSONAL_V1_OK", fixture, secret.Key)
	if items := response[api.Devices](t, author, "GET", devicesPath, nil, 200).Items; len(items) != 2 || items[0].Active || items[1].Active {
		t.Fatal("SDK did not revoke test device")
	}
}

func runPersonalTool(t *testing.T, binary, mode, witness string, fixture []byte, keys ...string) {
	t.Helper()
	exe, err := filepath.Abs("../../../" + binary)
	if err != nil {
		t.Fatal(err)
	}
	runPersonalCommand(t, []string{"dotnet", exe, mode}, witness, fixture, keys...)
}

func runPersonalCommand(t *testing.T, args []string, witness string, fixture []byte, keys ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdin = bytes.NewReader(fixture)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"HOME=" + cmd.Dir, "DOTNET_CLI_HOME=" + cmd.Dir, "DOTNET_NOLOGO=1", "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_ROOT=" + os.Getenv("DOTNET_ROOT")}
	report, err := cmd.CombinedOutput()
	for _, key := range keys {
		if bytes.Contains(report, []byte(key)) {
			t.Fatal("tool disclosed device key")
		}
	}
	if bytes.Contains(report, []byte("cosa1_")) || bytes.Contains(report, []byte("cosd1_")) {
		t.Fatal("tool disclosed a personal credential")
	}
	if err != nil || !bytes.Contains(report, []byte(witness)) {
		t.Fatalf("SDK failed: %v %s", err, report)
	}
}
