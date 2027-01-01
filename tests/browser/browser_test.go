package browser_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/platform/db"
	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
	"github.com/campusos/CampusOS/tests/fixtures"
)

// The provisioned identities never enter a reusable database or a file.
// Pass them only to this test process, not to CLI arguments or stdout.
func TestBrowser(t *testing.T) {
	if os.Getenv("CAMPUSOS_RUN_BROWSER") != "1" {
		t.Skip("run make modular-browser")
	}
	if os.Getenv("CAMPUSOS_TEST_DATABASE_URL") == "" {
		t.Fatal("browser tests require disposable PostgreSQL")
	}
	pattern := "*/*.spec.ts"
	if os.Getenv("CAMPUSOS_PERFORMANCE") == "1" {
		pattern = "performance/*.measure.ts"
	}
	specs, err := filepath.Glob(pattern)
	if err != nil || len(specs) == 0 {
		t.Fatal("browser cases missing")
	}
	// Use separate accounts and a fresh database for each test file.
	// Results cannot depend on another suite's board order or roles.
	for _, spec := range specs {
		t.Run(filepath.ToSlash(spec), func(t *testing.T) { runBrowser(t, spec) })
	}
}

func runBrowser(t *testing.T, spec string) {
	cfg, pool := fixtures.Instance(t)
	site, err := fixtures.Seed(t.Context(), db.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	// These scenarios exercise explicit password-only registration.
	switch filepath.ToSlash(spec) {
	case "identity/registration.spec.ts", "activities/campus.spec.ts", "moderation/review.spec.ts", "publishing/article.spec.ts":
		cfg.RegistrationOverride = "open"
	}
	managedProvider(t, &cfg, spec)
	mailbox := testMailbox(t, &cfg, spec)
	startConnector := connectorService(t, &cfg, pool, spec)
	var packages []string
	var examples []fixtures.PreviewCase
	if spec == "extensions/management.spec.ts" {
		if _, err := pool.Exec(t.Context(), `WITH c AS (
 INSERT INTO moderation.cases(board_id,target_kind,target_id,target_revision,author_id,created_at)
 VALUES($1,'thread',$2,$3,$4,clock_timestamp()-interval '25 hours') RETURNING id)
 INSERT INTO moderation.reports(case_id,reporter_id,reason) SELECT id,$5,'浏览器隔离样例' FROM c`, site.Board.ID, site.Shared.ID, site.Shared.Revision, site.Author.Account.ID, site.Reader.Account.ID); err != nil {
			t.Fatal(err)
		}
		pub := fixtures.NewPublisher(t)
		cfg.AdminExtensionKeys = pub.Trust
		packages = []string{pub.Bundle(t, "1.0.0"), pub.Bundle(t, "1.1.0", func(m *sdk.Manifest) {
			m.Rules = append(m.Rules, m.Rules[0])
			m.Rules[0].Hint = "backlog"
		})}
		examples = pub.Preview(t, packages[0])
	}
	cfg.WebDist = "../../apps/web/dist"
	cfg.AdminDist = "../../apps/admin/dist"
	service, err := app.Start(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := service.Stop(); err != nil {
			t.Error(err)
		}
	}()
	startConnector("http://" + service.Addr().String())
	login := func(p fixtures.Person) map[string]string {
		return map[string]string{"login": p.Login, "password": p.Password, "name": p.Account.DisplayName}
	}
	fixture, err := json.Marshal(map[string]any{
		"packages": packages,
		"preview":  examples,
		"mailbox":  mailbox,
		"root":     "http://" + service.Addr().String(),
		"author":   login(site.Author), "reader": login(site.Reader),
		"admin": login(site.Admin), "board": site.Board.ID,
		"shared": site.Shared.ID, "private": site.Private.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "--experimental-strip-types", "--test", spec)
	for _, item := range os.Environ() {
		name, _, _ := strings.Cut(item, "=")
		switch name {
		case "PATH", "HOME", "DISPLAY", "XAUTHORITY", "LANG", "TMPDIR", "TEMP", "TMP", "SystemRoot", "USERPROFILE",
			"PLAYWRIGHT_BROWSERS_PATH", "CAMPUSOS_BROWSER", "CAMPUSOS_SCREENSHOTS", "CAMPUSOS_HEADED":
			cmd.Env = append(cmd.Env, item)
		}
	}
	cmd.Env = append(cmd.Env, "CAMPUSOS_BROWSER_DATA="+string(fixture))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
